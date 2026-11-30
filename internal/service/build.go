package service

import (
	"context"
	nativeerrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	coreapi "github.com/e2engine/core/api"
	"github.com/e2engine/core/execute"
	coreaddress "github.com/e2engine/core/execute/address"
	corecall "github.com/e2engine/core/execute/call"
	corepersist "github.com/e2engine/core/execute/persist"
	"github.com/e2engine/core/execute/runtime"
	corerouter "github.com/e2engine/core/execute/runtime/router"
	coreservice "github.com/e2engine/core/execute/runtime/service"
	coreworker "github.com/e2engine/core/execute/worker"
	"github.com/e2engine/core/model"
	"github.com/e2engine/core/pkg/keys"
	corelog "github.com/e2engine/core/pkg/log"
	corescheduler "github.com/e2engine/core/scheduler"
	"github.com/e2engine/core/transport"
	"github.com/e2engine/core/transport/socket"
	repository "github.com/e2engine/repository/sqlite"
	dbconfig "github.com/e2engine/repository/sqlite/config"
	runnerapi "github.com/e2engine/runner-local/api"
	runnerconfig "github.com/e2engine/runner-local/pkg/config"
	telemetryclient "github.com/e2engine/telemetry-go"
	"github.com/ygrebnov/errorc"
	sharedfs "github.com/ygrebnov/fs"
	"github.com/ygrebnov/log"
	modellib "github.com/ygrebnov/model"

	"github.com/e2engine/cli/internal/config"
	"github.com/e2engine/cli/internal/runnerprocess"
	"github.com/e2engine/cli/internal/util/paths"
	"github.com/e2engine/cli/pkg/errors"
)

const appName = "e2engine"

type settings struct {
	buildRunner     bool
	listenInterface string
	hosts           map[string]string
}

type option func(*settings)

func withRunner() option {
	return func(s *settings) {
		s.buildRunner = true
	}
}

func withListenInterface(li string) option {
	return func(s *settings) {
		if li == "" {
			return
		}

		s.listenInterface = li
	}
}

func withHosts(hosts map[string]string) option {
	return func(s *settings) {
		if len(hosts) == 0 {
			return
		}

		s.hosts = hosts
	}
}

func build(ctx context.Context, opts ...option) (s *Service, buildErr error) {
	o := &settings{}
	for _, opt := range opts {
		opt(o)
	}

	serviceCloser := newCloser()

	defer func() {
		if buildErr != nil {
			buildErr = nativeerrors.Join(buildErr, serviceCloser.Close())
		}
	}()

	configOverrides := &ConfigOverrides{ListenInterface: o.listenInterface}

	cfg, err := LoadConfig(ctx, configOverrides)
	if err != nil {
		buildErr = err
		return
	}

	logger, err := BuildLogger(cfg.Logger)
	if err != nil {
		buildErr = err
		return
	}
	serviceCloser.Add(logger)

	repositories, dbCloser, err := BuildRepositories(ctx, cfg)
	if err != nil {
		buildErr = err
		return
	}
	serviceCloser.Add(dbCloser)

	var (
		scheduler     schedulerService
		runner        RunnerService
		producer      *transport.Producer
		rLauncher     runnerLauncher
		schedulerJobs chan execute.TestJob
		runnerJobs    chan execute.TestJob
	)

	if o.buildRunner {
		schedulerJobs = make(chan execute.TestJob, cfg.Scheduler.QueueSize)
		runnerJobs = schedulerJobs

		if cfg.Transport != nil && cfg.Transport.Kind == transport.KindSocket {
			sender := socket.NewSender(
				cfg.Transport.Socket,
				cfg.Transport.Address,
			)

			producer = transport.NewProducer(
				schedulerJobs,
				sender,
			)

			rLauncher = runnerprocess.NewLauncher(
				cfg.Transport.Address,
				logger,
				cfg.Runtime.E2EngineListenInterface,
				o.hosts,
			)
		}

		scheduler, err = buildSchedulerService(schedulerJobs)
		if err != nil {
			buildErr = err
			return
		}

		if cfg.Transport == nil || cfg.Transport.Kind == transport.KindDirect {
			runner, err = BuildRunnerService(
				cfg,
				logger,
				repositories,
				runnerJobs,
				o.hosts,
			)
			if err != nil {
				buildErr = err
				return
			}
		}
	}

	cService, err := buildCoreService(
		cfg,
		logger,
		repositories,
		scheduler,
	)
	if err != nil {
		buildErr = err
		return
	}

	telemetry := buildTelemetryService(ctx, cfg.Telemetry, logger)

	return newService(
		cfg,
		logger,
		serviceCloser,
		cService,
		runner,
		rLauncher,
		producer,
		schedulerJobs,
		telemetry,
	), nil
}

type ConfigOverrides struct {
	ListenInterface string
}

func LoadConfig(ctx context.Context, o *ConfigOverrides) (*config.Config, error) {
	// TODO: capture log message and add to log after it is initialized.
	configLogger, _ := corelog.NewSilentLogger()
	defer configLogger.Close()

	if o == nil {
		o = &ConfigOverrides{}
	}

	cfg, err := config.Load(ctx, configLogger, config.WithListenInterface(o.ListenInterface))
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func BuildLogger(cfg *log.Config) (corelog.Logger, error) {
	if cfg == nil {
		var err error
		cfg, err = config.GetDefaultLoggerConfig()
		if err != nil {
			return nil, err
		}
	}

	logger, err := corelog.NewLogger(cfg)
	if err != nil {
		if logger != nil {
			err = nativeerrors.Join(err, logger.Close())
		}

		return nil, errorc.WithCause(errors.ErrCannotInitializeLogger, err)
	}

	return logger, nil
}

func BuildRunnerService(
	cfg *config.Config,
	logger corelog.Logger,
	repositories coreapi.Repositories,
	tests <-chan execute.TestJob,
	hostsMapping map[string]string,
) (RunnerService, error) {
	stateUpdater := buildStateUpdaterService(
		repositories.TestExecution,
		repositories.TestSuiteExecution,
	)

	routerProvider := corerouter.NewProvider(cfg.Runtime.Router)
	callStoreFactory := corecall.NewStoreFactory(cfg.Runner.Calls)
	addressResolver, err := coreaddress.NewResolver(hostsMapping)
	if err != nil {
		return nil, err
	}
	serviceProvider := coreservice.NewProvider(
		cfg.Runtime.Service,
		logger,
		addressResolver,
	)

	testWorker := coreworker.NewWorker(
		cfg.Runner.Worker,
		logger,
		serviceProvider.GetGRPCMethodResolver(),
		addressResolver,
	)

	environment := runtime.NewEnvironmentController(
		cfg.Runtime,
		logger,
		serviceProvider,
		routerProvider,
		callStoreFactory,
	)

	return buildRunnerService(
		cfg.Runner,
		logger,
		testWorker,
		tests,
		stateUpdater,
		environment,
	)
}

func BuildRepositories(ctx context.Context, cfg *config.Config) (coreapi.Repositories, closer, error) {
	if cfg == nil || cfg.DB == nil {
		return coreapi.Repositories{}, nil, fmt.Errorf("database configuration is required")
	}
	if errValidate := modellib.ValidateWithDefaults(
		ctx, cfg.DB, modellib.WithRules(dbconfig.GetValidationRules()...),
	); errValidate != nil {
		return coreapi.Repositories{}, nil, errValidate
	}
	dataPath, err := getDataDir()
	if err != nil {
		return coreapi.Repositories{}, nil, err
	}
	dbPath := filepath.Join(dataPath, cfg.DB.Name)
	if strings.ContainsRune(dbPath, '?') || strings.HasPrefix(dbPath, "file:") {
		return coreapi.Repositories{}, nil, fmt.Errorf("unsafe database path %q", dbPath)
	}
	defaultDataDir := strings.TrimSpace(os.Getenv("E2ENGINE_DATA_DIR")) == ""
	if errPrepare := prepareDataDir(dataPath, defaultDataDir); errPrepare != nil {
		return coreapi.Repositories{}, nil, errPrepare
	}

	dbConn, err := repository.Open(ctx, dbPath, cfg.DB)
	if err != nil {
		return coreapi.Repositories{}, nil, err
	}

	repositories := repository.NewRepositories(dbConn)

	return repositories, dbConn, nil
}

func getDataDir() (string, error) {
	if path := strings.TrimSpace(os.Getenv("E2ENGINE_DATA_DIR")); path != "" {
		if !filepath.IsAbs(path) {
			return "", fmt.Errorf("E2ENGINE_DATA_DIR must be an absolute path")
		}
		return path, nil
	}

	return paths.GetDataDir(appName)
}

func prepareDataDir(path string, migrateDefault bool) error {
	_, beforeErr := os.Lstat(path)
	if beforeErr != nil && !os.IsNotExist(beforeErr) {
		return beforeErr
	}
	created := os.IsNotExist(beforeErr)
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("unsafe data directory %q", path)
	}
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := sharedfs.ValidatePrivateDirectory(dir); err != nil {
		if nativeerrors.Is(err, sharedfs.ErrInsecurePermissions) && (created || migrateDefault) {
			return sharedfs.SetPrivateDirectory(dir)
		}
		return err
	}
	return nil
}

func buildSchedulerService(tests chan<- execute.TestJob) (schedulerService, error) {
	return corescheduler.NewScheduler(tests)
}

func buildStateUpdaterService(
	testExecution corepersist.TestExecutionRepository,
	testSuiteExecution corepersist.TestSuiteExecutionRepository,
) stateUpdaterService {
	return corepersist.NewUpdater(testExecution, testSuiteExecution)
}

type environmentController interface {
	Acquire(
		ctx context.Context,
		instanceID string,
		env *model.Environment,
	) (*runtime.EnvironmentInstance, bool, error)

	Release(
		ctx context.Context,
		instanceID string,
	) error
	ReleaseAll(ctx context.Context) error
}

var _ environmentController = (*runtime.EnvironmentController)(nil)

func buildRunnerService(
	cfg *runnerconfig.Config,
	logger corelog.Logger,
	testWorker execute.Worker[execute.TestJob, execute.TestExecutionResult],
	tests <-chan execute.TestJob,
	stateUpdater stateUpdaterService,
	environment environmentController,
) (RunnerService, error) {
	return runnerapi.NewService(
		cfg,
		runnerapi.WithLogger(logger),
		runnerapi.WithTestWorker(testWorker),
		runnerapi.WithTestJobsChannel(tests),
		runnerapi.WithStateUpdater(stateUpdater),
		runnerapi.WithEnvironmentController(environment),
	)
}

func buildCoreService(
	cfg *config.Config,
	logger corelog.Logger,
	repositories coreapi.Repositories,
	scheduler schedulerService,
) (*coreapi.Service, error) {
	opts := []coreapi.Option{
		coreapi.WithLogger(logger),
		coreapi.WithRuntimeConfig(cfg.Runtime),
	}

	if scheduler != nil {
		opts = append(opts, coreapi.WithScheduler(scheduler))
	}

	return coreapi.NewService(
		repositories,
		opts...,
	)
}

func buildTelemetryService(
	ctx context.Context,
	cfg *telemetryclient.Config,
	logger corelog.Logger,
) TelemetryClient {
	client, err := telemetryclient.NewClient(cfg)
	if err != nil {
		logger.Debug(
			"failed to construct telemetry client",
			log.Err(keys.Cause, err),
		)

		return nil
	}

	if errInit := client.Initialize(ctx); errInit != nil {
		logger.Debug(
			"failed to initialize telemetry client",
			log.Err(keys.Cause, errInit),
		)

		return nil
	}

	return client
}
