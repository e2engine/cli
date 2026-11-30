package fs_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/e2engine/core/model"
	coreerrors "github.com/e2engine/core/pkg/errors"
	"github.com/e2engine/core/pkg/keys"
	"github.com/ygrebnov/errorc"
	"gopkg.in/yaml.v3"

	"github.com/e2engine/cli/internal/fs"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		content  string
		want     *model.Environment
	}{
		{
			name:     "yaml",
			filename: "environment.yaml",
			content: `
kind: Environment
name: local
version: 1.0.0
description: Local environment
`,
			want: &model.Environment{
				Kind:        model.ResourceKindEnvironment,
				Name:        "local",
				Version:     "1.0.0",
				Description: "Local environment",
			},
		},
		{
			name:     "yml",
			filename: "environment.yml",
			content: `
kind: Environment
name: local
version: 1.0.0
`,
			want: &model.Environment{
				Kind:    model.ResourceKindEnvironment,
				Name:    "local",
				Version: "1.0.0",
			},
		},
		{
			name:     "json",
			filename: "environment.json",
			content: `{
				"kind": "Environment",
				"name": "local",
				"version": "1.0.0",
				"description": "Local environment"
			}`,
			want: &model.Environment{
				Kind:        model.ResourceKindEnvironment,
				Name:        "local",
				Version:     "1.0.0",
				Description: "Local environment",
			},
		},
		{
			name:     "uppercase extension",
			filename: "environment.YAML",
			content: `
kind: Environment
name: local
version: 1.0.0
`,
			want: &model.Environment{
				Kind:    model.ResourceKindEnvironment,
				Name:    "local",
				Version: "1.0.0",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, tt.filename, tt.content)

			got, err := fs.Load[model.Environment](path, model.EntityKindEnvironment)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}

			if got.Kind != tt.want.Kind {
				t.Errorf("Kind = %q, want %q", got.Kind, tt.want.Kind)
			}
			if got.Name != tt.want.Name {
				t.Errorf("Name = %q, want %q", got.Name, tt.want.Name)
			}
			if got.Version != tt.want.Version {
				t.Errorf("Version = %q, want %q", got.Version, tt.want.Version)
			}
			if got.Description != tt.want.Description {
				t.Errorf(
					"Description = %q, want %q",
					got.Description,
					tt.want.Description,
				)
			}
		})
	}
}

func TestLoad_InvalidContent(t *testing.T) {
	tests := []struct {
		name            string
		filename        string
		content         string
		expectedMessage string
	}{
		{
			name:            "invalid yaml syntax",
			filename:        "environment.yaml",
			content:         "name: [",
			expectedMessage: "invalid spec, spec.kind: environment, validation:",
		},
		{
			name:     "invalid yaml field type",
			filename: "environment.yml",
			content:  "spec:\n  services:\n    - e2engine_port: not-a-port\n",
			expectedMessage: "invalid spec, spec.kind: environment, " +
				"validation: line 3: cannot unmarshal !!str `not-a-port` into int",
		},
		{
			name:            "invalid json syntax",
			filename:        "environment.json",
			content:         `{"name":`,
			expectedMessage: "invalid spec, spec.kind: environment, validation:",
		},
		{
			name:     "invalid json field type",
			filename: "environment.json",
			content:  `{"spec":{"services":[{"e2engine_port":"not-a-port"}]}}`,
			expectedMessage: "invalid spec, spec.kind: environment, " +
				"fields: spec.services.0.e2engine_port, " +
				"validation: json: cannot unmarshal string into " +
				"Go struct field Environment.spec.services.0.e2engine_port of type int",
		},
		{
			name:            "invalid json root type",
			filename:        "environment.json",
			content:         `[]`,
			expectedMessage: "invalid spec, spec.kind: environment, validation: json: cannot unmarshal array",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, tt.filename, tt.content)

			got, err := fs.Load[model.Environment](path, model.EntityKindEnvironment)

			if !errors.Is(err, coreerrors.ErrInvalidSpec) {
				t.Fatalf("Load() error = %v, want ErrInvalidSpec", err)
			}

			if got != nil {
				t.Errorf("Load() = %#v, want nil", got)
			}

			if !strings.Contains(err.Error(), tt.expectedMessage) {
				t.Errorf(
					"Load() error = %q, want to contain %q",
					err.Error(),
					tt.expectedMessage,
				)
			}
		})
	}
}

func TestLoad_JSONTypeErrorInChain(t *testing.T) {
	path := writeFile(
		t,
		"environment.json",
		`{"spec":{"services":[{"e2engine_port":"not-a-port"}]}}`,
	)

	_, err := fs.Load[model.Environment](path, model.EntityKindEnvironment)
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("Load() error = %v, want *json.UnmarshalTypeError", err)
	}

	validation, ok := errorc.Lookup[error](err, keys.Validation)
	if !ok || validation != typeErr {
		t.Fatalf("validation field = %v, want original type error", validation)
	}
}

func TestLoad_YAMLTypeErrorInChain(t *testing.T) {
	path := writeFile(
		t,
		"environment.yaml",
		"spec:\n  services:\n    - e2engine_port: not-a-port\n",
	)

	_, err := fs.Load[model.Environment](path, model.EntityKindEnvironment)
	var typeErr *yaml.TypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("Load() error = %v, want *yaml.TypeError", err)
	}

	validation, ok := errorc.Lookup[error](err, keys.Validation)
	if !ok || !errors.Is(validation, typeErr) {
		t.Fatalf("validation field = %v, want YAML type error", validation)
	}
}

func TestLoad_UnsupportedFileType(t *testing.T) {
	path := writeFile(
		t,
		"environment.txt",
		"kind: Environment\nname: local\n",
	)

	got, err := fs.Load[model.Environment](path, model.EntityKindEnvironment)

	if !errors.Is(err, coreerrors.ErrUnsupportedFileType) {
		t.Fatalf(
			"Load() error = %v, want %v",
			err,
			coreerrors.ErrUnsupportedFileType,
		)
	}
	if got != nil {
		t.Errorf("Load() = %#v, want nil", got)
	}
}

func TestLoad_FileDoesNotExist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")

	got, err := fs.Load[model.Environment](path, model.EntityKindEnvironment)

	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
	if got != nil {
		t.Errorf("Load() = %#v, want nil", got)
	}
}

func TestLoad_Directory(t *testing.T) {
	path := t.TempDir()

	got, err := fs.Load[model.Environment](path, model.EntityKindEnvironment)

	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
	if got != nil {
		t.Errorf("Load() = %#v, want nil", got)
	}
}

func writeFile(
	t *testing.T,
	name string,
	content string,
) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	return path
}
