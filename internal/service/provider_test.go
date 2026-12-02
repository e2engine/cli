package service

import (
	"context"
	nativeerrors "errors"
	"testing"

	corekeys "github.com/e2engine/core/pkg/keys"
	"github.com/ygrebnov/errorc"

	clierrors "github.com/e2engine/cli/pkg/errors"
)

func TestProvider_Close_NilProvider(t *testing.T) {
	var provider *Provider

	if err := provider.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestProvider_Close_NotInitialized(t *testing.T) {
	provider := NewProvider()

	if err := provider.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestProvider_Get_ReturnsCachedError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	provider := NewProvider()

	_, err1 := provider.Get(ctx, nil)
	if err1 == nil {
		t.Fatal("first Get() error = nil, want error")
	}

	_, err2 := provider.Get(context.Background(), nil)
	if err2 == nil {
		t.Fatal("second Get() error = nil, want error")
	}

	if err1 != err2 {
		t.Fatalf(
			"Get() errors differ: first = %v, second = %v",
			err1,
			err2,
		)
	}
}

func TestProvider_Close_WrapsServiceError(t *testing.T) {
	closeErr := nativeerrors.New("close failed")

	provider := &Provider{
		app: &Service{
			closer: &closerStack{
				stack: []closer{
					&providerTestCloser{err: closeErr},
				},
			},
		},
	}

	err := provider.Close()
	if err == nil {
		t.Fatal("Close() error = nil, want error")
	}

	if !nativeerrors.Is(err, clierrors.ErrFailedToCloseService) {
		t.Fatalf(
			"Close() error = %v, want errors.Is(..., ErrFailedToCloseService)",
			err,
		)
	}
	if !nativeerrors.Is(err, closeErr) {
		t.Fatalf("Close() error = %v, want close error in chain", err)
	}
	if cause, ok := errorc.Lookup[error](err, corekeys.Cause); !ok ||
		!nativeerrors.Is(cause, closeErr) {
		t.Fatalf("Close() cause = %v, want %v", cause, closeErr)
	}
}

type providerTestCloser struct {
	err error
}

func (c *providerTestCloser) Close() error {
	return c.err
}
