package service

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/e2engine/core/execute"
	dbconfig "github.com/e2engine/repository/sqlite/config"

	"github.com/e2engine/cli/internal/config"
	"github.com/e2engine/cli/internal/util/paths"
)

func TestWithRunner(t *testing.T) {
	s := &settings{}

	withRunner()(s)

	if !s.buildRunner {
		t.Fatal("withRunner() did not enable buildRunner")
	}
}

func TestGetDataDir_FromEnvironment(t *testing.T) {
	want := filepath.Join(
		t.TempDir(),
		"e2engine-data",
	)

	t.Setenv("E2ENGINE_DATA_DIR", want)

	got, err := getDataDir()
	if err != nil {
		t.Fatalf("getDataDir() error = %v", err)
	}

	if got != want {
		t.Fatalf(
			"getDataDir() = %q, want %q",
			got,
			want,
		)
	}
}

func TestGetDataDir_TrimsEnvironment(t *testing.T) {
	want := filepath.Join(
		t.TempDir(),
		"e2engine-data",
	)

	t.Setenv(
		"E2ENGINE_DATA_DIR",
		"  "+want+"  ",
	)

	got, err := getDataDir()
	if err != nil {
		t.Fatalf("getDataDir() error = %v", err)
	}

	if got != want {
		t.Fatalf(
			"getDataDir() = %q, want %q",
			got,
			want,
		)
	}
}

func TestGetDataDir_RejectsRelativeEnvironment(t *testing.T) {
	t.Setenv("E2ENGINE_DATA_DIR", "relative/data")
	if _, err := getDataDir(); err == nil {
		t.Fatal("accepted relative data directory")
	}
}

func TestGetDataDir_Default(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "empty",
			value: "",
		},
		{
			name:  "whitespace",
			value: "   ",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(
				"E2ENGINE_DATA_DIR",
				test.value,
			)

			want, err := paths.GetDataDir(appName)
			if err != nil {
				t.Fatalf(
					"paths.GetDataDir() error = %v",
					err,
				)
			}

			got, err := getDataDir()
			if err != nil {
				t.Fatalf(
					"getDataDir() error = %v",
					err,
				)
			}

			if got != want {
				t.Fatalf(
					"getDataDir() = %q, want %q",
					got,
					want,
				)
			}
		})
	}
}

func TestBuildSchedulerService(t *testing.T) {
	jobs := make(chan execute.TestJob, 1)

	scheduler, err := buildSchedulerService(jobs)
	if err != nil {
		t.Fatalf(
			"buildSchedulerService() error = %v",
			err,
		)
	}

	if scheduler == nil {
		t.Fatal("buildSchedulerService() = nil")
	}
}

func TestBuildLogger_DefaultConfig(t *testing.T) {
	logger, err := BuildLogger(nil)
	if err != nil {
		t.Fatalf("BuildLogger() error = %v", err)
	}
	if logger == nil {
		t.Fatal("BuildLogger() = nil")
	}

	t.Cleanup(func() {
		if err := logger.Close(); err != nil {
			t.Errorf("logger.Close() error = %v", err)
		}
	})
}

func TestBuildRepositories(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "e2engine")
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)

	cfg := &config.Config{
		DB: &dbconfig.Config{
			Name:         "e2engine.sqlite",
			Driver:       "sqlite",
			MaxOpenConns: 1,
			MaxIdleConns: 1,
		},
	}

	repositories, closer, err := BuildRepositories(
		context.Background(),
		cfg,
	)
	if err != nil {
		t.Fatalf(
			"BuildRepositories() error = %v",
			err,
		)
	}

	if closer == nil {
		t.Fatal("BuildRepositories() closer = nil")
	}

	t.Cleanup(func() {
		if err := closer.Close(); err != nil {
			t.Errorf("closer.Close() error = %v", err)
		}
	})

	// Check whichever repository fields are guaranteed by coreapi.Repositories.
	if repositories.Environment == nil {
		t.Error("repositories.Environment = nil")
	}
	if repositories.Test == nil {
		t.Error("repositories.Test = nil")
	}
	if repositories.TestExecution == nil {
		t.Error("repositories.TestExecution = nil")
	}
}

func TestBuildRepositoriesRejectsUnsafeDBName(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)
	cfg := &config.Config{DB: &dbconfig.Config{Name: "../outside.sqlite", Driver: "sqlite"}}
	repos, closer, err := BuildRepositories(context.Background(), cfg)
	if err == nil || closer != nil || repos.Environment != nil {
		t.Fatalf("BuildRepositories() = %v, %v, %v; want rejection", repos, closer, err)
	}
}

func TestBuildRepositoriesRejectsDBSymlink(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)
	target := filepath.Join(t.TempDir(), "target.sqlite")
	if err := os.WriteFile(target, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dataDir, "e2engine.sqlite")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	cfg := &config.Config{DB: &dbconfig.Config{Name: "e2engine.sqlite", Driver: "sqlite"}}
	_, closer, err := BuildRepositories(context.Background(), cfg)
	if err == nil || closer != nil {
		t.Fatalf("BuildRepositories() closer = %v, error = %v; want rejection", closer, err)
	}
	content, err := os.ReadFile(target)
	if err != nil || string(content) != "preserve" {
		t.Fatalf("target changed: %q, %v", content, err)
	}
}

func TestBuildRepositoriesRejectsDSNInDataDir(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data?mode=memory")
	t.Setenv("E2ENGINE_DATA_DIR", dataDir)
	cfg := &config.Config{DB: &dbconfig.Config{Name: "e2engine.sqlite", Driver: "sqlite"}}
	_, closer, err := BuildRepositories(context.Background(), cfg)
	if err == nil || closer != nil {
		t.Fatalf("BuildRepositories() closer = %v, error = %v; want rejection", closer, err)
	}
}

func TestPrepareDataDirPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not Windows ACLs")
	}
	path := filepath.Join(t.TempDir(), "data")
	if err := prepareDataDir(path, false); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("data directory mode = %o, want 700", got)
	}
}

func TestPrepareDataDirRejectsPublicDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not Windows ACLs")
	}
	path := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := prepareDataDir(path, false); err == nil {
		t.Fatal("accepted public data directory")
	}
}

func TestPrepareDataDirMigratesDefault(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not Windows ACLs")
	}
	path := filepath.Join(t.TempDir(), "e2engine")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := prepareDataDir(path, true); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("data directory mode = %o, want 700", got)
	}
}

func TestPrepareDataDirRejectsSymlink(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "data")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := prepareDataDir(link, false); err == nil {
		t.Fatal("accepted symlink data directory")
	}
}
