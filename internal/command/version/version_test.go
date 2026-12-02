package version

import (
	"bytes"
	"context"
	"encoding/json"
	"runtime"
	"testing"
	"time"

	"github.com/e2engine/core/model"
	"github.com/ygrebnov/render"
	"gopkg.in/yaml.v3"

	"github.com/e2engine/cli/internal/output"
)

func TestHandlerRunProductionVersion(t *testing.T) {
	tests := []struct {
		name   string
		format render.Format
		decode func(*testing.T, []byte) map[string]any
	}{
		{name: "JSON", format: render.FormatJSON, decode: decodeJSONMap},
		{name: "YAML", format: render.FormatYAML, decode: decodeYAMLMap},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var writer bytes.Buffer
			handler := NewHandler("v0.3.0", "production")

			err := handler.Run(context.Background(), Params{
				Writer: &writer,
				Output: output.Settings{Format: test.format},
			})
			if err != nil {
				t.Fatal(err)
			}

			value := test.decode(t, writer.Bytes())
			if len(value) != 2 {
				t.Fatalf("rendered fields = %#v, want version and go_version", value)
			}
			if value["version"] != "v0.3.0" {
				t.Fatalf("version = %#v, want v0.3.0", value["version"])
			}
			if value["go_version"] != runtime.Version() {
				t.Fatalf("go_version = %#v, want %q", value["go_version"], runtime.Version())
			}
		})
	}
}

func TestHandlerRunDetailedVersion(t *testing.T) {
	setBuildMetadata(t)

	tests := []struct {
		name         string
		buildProfile string
		verbose      bool
	}{
		{name: "development", buildProfile: "development"},
		{name: "production verbose", buildProfile: "production", verbose: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var writer bytes.Buffer
			handler := NewHandler("v0.3.0", test.buildProfile)

			err := handler.Run(context.Background(), Params{
				Writer: &writer,
				Output: output.Settings{
					Format:    render.FormatJSON,
					IsVerbose: test.verbose,
				},
			})
			if err != nil {
				t.Fatal(err)
			}

			var value model.Version
			if err := json.Unmarshal(writer.Bytes(), &value); err != nil {
				t.Fatalf("decode output: %v", err)
			}
			if value.Version != "v0.3.0" ||
				value.BuildTime != time.Date(2026, time.November, 11, 10, 30, 0, 0, time.UTC) ||
				value.GitCommit != "0123456789abcdef" ||
				value.GitTreeDirty ||
				value.GoVersion != runtime.Version() ||
				value.Compiler != runtime.Compiler ||
				value.Platform != runtime.GOOS+"/"+runtime.GOARCH {
				t.Fatalf("rendered version = %#v", value)
			}
		})
	}
}

func TestAdjustVersion(t *testing.T) {
	tests := []struct {
		name string
		in   model.Version
		want string
	}{
		{
			name: "release version unchanged",
			in: model.Version{
				Version:      "1.2.3",
				GitCommit:    "abcdef123456",
				GitTreeDirty: true,
			},
			want: "1.2.3",
		},
		{
			name: "development with long commit",
			in: model.Version{
				GitCommit: "abcdef123456",
			},
			want: "devel+abcdef1",
		},
		{
			name: "development with short commit",
			in: model.Version{
				GitCommit: "abc123",
			},
			want: "devel+abc123",
		},
		{
			name: "development without commit",
			in:   model.Version{},
			want: "devel+unknown",
		},
		{
			name: "dirty development build",
			in: model.Version{
				GitCommit:    "abcdef123456",
				GitTreeDirty: true,
			},
			want: "devel+abcdef1.dirty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := adjustVersion(tt.in)

			if got.Version != tt.want {
				t.Errorf(
					"adjustVersion().Version = %q, want %q",
					got.Version,
					tt.want,
				)
			}
		})
	}
}

func TestParseBuildTime(t *testing.T) {
	original := buildTime
	t.Cleanup(func() {
		buildTime = original
	})

	buildTime = "2026-09-22T08:15:30.123456789Z"

	got := parseBuildTime()

	want := time.Date(
		2026, time.September, 22,
		8, 15, 30, 123456789,
		time.UTC,
	)

	if !got.Equal(want) {
		t.Errorf("parseBuildTime() = %v, want %v", got, want)
	}
}

func TestParseBuildTime_Invalid(t *testing.T) {
	original := buildTime
	t.Cleanup(func() {
		buildTime = original
	})

	buildTime = "invalid"

	got := parseBuildTime()

	if !got.IsZero() {
		t.Errorf("parseBuildTime() = %v, want zero time", got)
	}
}

func decodeJSONMap(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("decode JSON output: %v", err)
	}
	return value
}

func decodeYAMLMap(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var value map[string]any
	if err := yaml.Unmarshal(data, &value); err != nil {
		t.Fatalf("decode YAML output: %v", err)
	}
	return value
}

func setBuildMetadata(t *testing.T) {
	t.Helper()
	originalBuildTime := buildTime
	originalGitCommit := gitCommit
	originalGitTreeState := gitTreeState
	t.Cleanup(func() {
		buildTime = originalBuildTime
		gitCommit = originalGitCommit
		gitTreeState = originalGitTreeState
	})
	buildTime = "2026-11-11T10:30:00Z"
	gitCommit = "0123456789abcdef"
	gitTreeState = "clean"
}
