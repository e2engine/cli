package main

import (
	"context"
	stderrors "errors"
	"fmt"
	"testing"
	"time"

	coreerrors "github.com/e2engine/core/pkg/errors"
	telemetryclient "github.com/e2engine/telemetry-go"
	"github.com/spf13/cobra"

	"github.com/e2engine/cli/internal/output"
)

type telemetryClientStub struct {
	disabled bool
	events   []telemetryclient.Event
}

func (*telemetryClientStub) Initialize(context.Context) error { return nil }

func (c *telemetryClientStub) IsDisabled() bool { return c.disabled }

func (c *telemetryClientStub) SendEvents(_ context.Context, events []telemetryclient.Event) error {
	c.events = append(c.events, events...)
	return nil
}

func TestGetTelemetryOperation(t *testing.T) {
	settings := new(output.Settings)
	tests := []struct {
		name string
		cmd  *cobra.Command
		want telemetryclient.Operation
	}{
		{name: "environment create", cmd: newCreateEnvironmentCommand(nil, settings), want: telemetryclient.OperationEnvironmentCreate},
		{name: "environment get", cmd: newGetEnvironmentCommand(nil, settings), want: telemetryclient.OperationEnvironmentGet},
		{name: "environment list", cmd: newGetEnvironmentsCommand(nil, settings), want: telemetryclient.OperationEnvironmentList},
		{name: "environment delete", cmd: newDeleteEnvironmentCommand(nil, settings), want: telemetryclient.OperationEnvironmentDelete},
		{name: "test create", cmd: newCreateTestCommand(nil, settings), want: telemetryclient.OperationTestCreate},
		{name: "test get", cmd: newGetTestCommand(nil, settings), want: telemetryclient.OperationTestGet},
		{name: "test list", cmd: newGetTestsCommand(nil, settings), want: telemetryclient.OperationTestList},
		{name: "test delete", cmd: newDeleteTestCommand(nil, settings), want: telemetryclient.OperationTestDelete},
		{name: "suite create", cmd: newCreateTestSuiteCommand(nil, settings), want: telemetryclient.OperationSuiteCreate},
		{name: "suite get", cmd: newGetTestSuiteCommand(nil, settings), want: telemetryclient.OperationSuiteGet},
		{name: "suite list", cmd: newGetTestSuitesCommand(nil, settings), want: telemetryclient.OperationSuiteList},
		{name: "suite delete", cmd: newDeleteTestSuiteCommand(nil, settings), want: telemetryclient.OperationSuiteDelete},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, supported := getTelemetryOperation(test.cmd)
			if !supported || got != test.want {
				t.Fatalf("getTelemetryOperation() = (%q, %v), want (%q, true)", got, supported, test.want)
			}
		})
	}
}

func TestGetTelemetryOperationRejectsUnsupportedCommands(t *testing.T) {
	tests := []struct {
		name string
		cmd  *cobra.Command
	}{
		{name: "nil command"},
		{name: "missing annotation", cmd: &cobra.Command{Use: "validate"}},
		{
			name: "unknown annotation",
			cmd: &cobra.Command{
				Use:         "future",
				Annotations: telemetryOperationAnnotations("future.operation"),
			},
		},
		{name: "unsupported execution command", cmd: newGetTestExecutionCommand(nil, new(output.Settings))},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			operation, supported := getTelemetryOperation(test.cmd)
			if supported || operation != "" {
				t.Fatalf("getTelemetryOperation() = (%q, %v), want (empty, false)", operation, supported)
			}
		})
	}
}

func TestGetTelemetryResult(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		wantOutcome  telemetryclient.OperationOutcome
		wantCategory telemetryclient.OperationErrorCategory
		wantCode     telemetryclient.OperationErrorCode
	}{
		{name: "success", wantOutcome: telemetryclient.OperationOutcomeSuccess},
		{
			name:         "deadline",
			err:          fmt.Errorf("wrapped: %w", context.DeadlineExceeded),
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryTimeout,
			wantCode:     telemetryclient.OperationErrorCodeTimeout,
		},
		{
			name:         "invalid spec",
			err:          fmt.Errorf("wrapped: %w", coreerrors.ErrInvalidSpec),
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryValidation,
			wantCode:     telemetryclient.OperationErrorCodeInvalidPayload,
		},
		{
			name:         "invalid cursor",
			err:          coreerrors.ErrInvalidCursor,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryValidation,
			wantCode:     telemetryclient.OperationErrorCodeInvalidPageTraversal,
		},
		{
			name:         "ambiguous reference",
			err:          coreerrors.ErrEntityPrefixAmbiguous,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryValidation,
			wantCode:     telemetryclient.OperationErrorCodeTooManyResults,
		},
		{
			name:         "not found",
			err:          coreerrors.ErrEntityNotFound,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryNotFound,
			wantCode:     telemetryclient.OperationErrorCodeResourceNotFound,
		},
		{
			name:         "already exists",
			err:          coreerrors.ErrEntityAlreadyExists,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryConflict,
			wantCode:     telemetryclient.OperationErrorCodeResourceAlreadyExists,
		},
		{
			name:         "conflict",
			err:          coreerrors.ErrEntityConflict,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryConflict,
			wantCode:     telemetryclient.OperationErrorCodeResourceConflict,
		},
		{
			name:         "unknown",
			err:          stderrors.New("unexpected"),
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryUnknown,
			wantCode:     telemetryclient.OperationErrorCodeUnknownError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			outcome, category, code := getTelemetryResult(test.err)
			if outcome != test.wantOutcome || category != test.wantCategory || code != test.wantCode {
				t.Fatalf(
					"getTelemetryResult() = (%q, %q, %q), want (%q, %q, %q)",
					outcome,
					category,
					code,
					test.wantOutcome,
					test.wantCategory,
					test.wantCode,
				)
			}
		})
	}
}

func TestSendTelemetrySkipsDisabledAndUnsupported(t *testing.T) {
	supported := &cobra.Command{
		Annotations: telemetryOperationAnnotations(telemetryclient.OperationTestGet),
	}

	disabled := &telemetryClientStub{disabled: true}
	sendTelemetry(context.Background(), disabled, nil, supported, time.Second, "v1.2.3", nil)
	if len(disabled.events) != 0 {
		t.Fatalf("disabled client received %d events", len(disabled.events))
	}

	enabled := new(telemetryClientStub)
	sendTelemetry(context.Background(), enabled, nil, &cobra.Command{}, time.Second, "v1.2.3", nil)
	if len(enabled.events) != 0 {
		t.Fatalf("unsupported command produced %d events", len(enabled.events))
	}
}

func TestSendTelemetryCreatesSupportedEvent(t *testing.T) {
	client := new(telemetryClientStub)
	cmd := &cobra.Command{
		Annotations: telemetryOperationAnnotations(telemetryclient.OperationSuiteDelete),
	}

	sendTelemetry(context.Background(), client, nil, cmd, 1250*time.Millisecond, "v1.2.3", nil)

	if len(client.events) != 1 {
		t.Fatalf("sent events = %d, want 1", len(client.events))
	}

	event := client.events[0]
	if event.Operation != telemetryclient.OperationSuiteDelete ||
		event.Outcome != telemetryclient.OperationOutcomeSuccess ||
		event.Source != telemetryclient.EventSourceCLI ||
		event.DurationMS != 1250 ||
		event.Version != "v1.2.3" {
		t.Fatalf("unexpected event: %#v", event)
	}
}
