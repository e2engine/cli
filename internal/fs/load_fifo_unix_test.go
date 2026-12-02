//go:build aix || darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package fs_test

import (
	"errors"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/e2engine/core/model"
	coreerrors "github.com/e2engine/core/pkg/errors"

	"github.com/e2engine/cli/internal/fs"
)

func TestLoadFIFORejectsWithoutBlocking(t *testing.T) {
	path := filepath.Join(t.TempDir(), "environment.yaml")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := fs.Load[model.Environment](path, model.EntityKindEnvironment)
		result <- err
	}()
	select {
	case err := <-result:
		if !errors.Is(err, coreerrors.ErrInaccessiblePath) {
			t.Fatalf("error = %v, want ErrInaccessiblePath", err)
		}
	case <-time.After(time.Second):
		t.Fatal("FIFO read blocked")
	}
}
