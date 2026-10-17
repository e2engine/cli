package service

import (
	"context"
	"sync"

	"github.com/e2engine/core/pkg/keys"
	"github.com/ygrebnov/errorc"

	"github.com/e2engine/cli/pkg/errors"
)

type Provider struct {
	once sync.Once

	buildRunner bool

	app *Service
	err error
}

func NewProvider() *Provider {
	return &Provider{}
}

func NewProviderWithRunner() *Provider {
	return &Provider{
		buildRunner: true,
	}
}

type BuildServiceParams struct {
	ListenInterface string
	Hosts           map[string]string
}

func (p *Provider) Get(ctx context.Context, params *BuildServiceParams) (*Service, error) {
	p.once.Do(func() {
		var opts []option

		if p.buildRunner {
			opts = append(opts, withRunner())
		}

		opts = applyParams(opts, params)

		p.app, p.err = build(ctx, opts...)
	})

	if p.err != nil {
		return nil, p.err
	}

	return p.app, nil
}

func applyParams(opts []option, params *BuildServiceParams) []option {
	if params == nil {
		return opts
	}

	if params.ListenInterface != "" {
		opts = append(opts, withListenInterface(params.ListenInterface))
	}

	if len(params.Hosts) > 0 {
		opts = append(opts, withHosts(params.Hosts))
	}

	return opts
}

func (p *Provider) Close() error {
	if p == nil {
		return nil
	}
	if p.app == nil {
		return nil
	}

	if err := p.app.Close(); err != nil {
		return errorc.With(errors.ErrFailedToCloseService, errorc.Error(keys.Cause, err))
	}

	return nil
}
