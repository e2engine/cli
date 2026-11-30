package main

import (
	"context"
	stderrors "errors"
	"time"
	"uuid"

	coreerrors "github.com/e2engine/core/pkg/errors"
	"github.com/e2engine/core/pkg/log"
	telemetryclient "github.com/e2engine/telemetry-go"
	"github.com/spf13/cobra"

	"github.com/e2engine/cli/internal/service"
)

func sendTelemetry(
	ctx context.Context,
	telemetryClient service.TelemetryClient,
	logger log.Logger,
	cmd *cobra.Command,
	duration time.Duration,
	version string,
	err error,
) {
	if telemetryClient == nil || telemetryClient.IsDisabled() {
		return
	}

	operation, supported := getTelemetryOperation(cmd)
	if !supported {
		return
	}

	outcome, errorCategory, errorCode := getTelemetryResult(err)

	event := telemetryclient.NewEvent(
		uuid.New(),
		telemetryclient.EventSourceCLI,
		operation,
		outcome,
		duration,
		errorCategory,
		errorCode,
		version,
	)

	telemetryErr := telemetryClient.SendEvents(
		ctx,
		[]telemetryclient.Event{event},
	)
	if telemetryErr != nil {
		logger.Debug(
			"failed to send telemetry event",
			log.Err("err", telemetryErr),
		)
	}
}

const telemetryOperationAnnotation = "telemetry.operation"

func telemetryOperationAnnotations(operation telemetryclient.Operation) map[string]string {
	return map[string]string{telemetryOperationAnnotation: string(operation)}
}

func getTelemetryOperation(cmd *cobra.Command) (telemetryclient.Operation, bool) {
	if cmd == nil {
		return "", false
	}

	value, exists := cmd.Annotations[telemetryOperationAnnotation]
	if !exists {
		return "", false
	}

	operation := telemetryclient.Operation(value)
	switch operation {
	case telemetryclient.OperationEnvironmentList,
		telemetryclient.OperationEnvironmentGet,
		telemetryclient.OperationEnvironmentCreate,
		telemetryclient.OperationEnvironmentDelete,
		telemetryclient.OperationTestList,
		telemetryclient.OperationTestGet,
		telemetryclient.OperationTestCreate,
		telemetryclient.OperationTestDelete,
		telemetryclient.OperationSuiteList,
		telemetryclient.OperationSuiteGet,
		telemetryclient.OperationSuiteCreate,
		telemetryclient.OperationSuiteDelete:
		return operation, true
	default:
		return "", false
	}
}

func getTelemetryResult(err error) (
	outcome telemetryclient.OperationOutcome,
	category telemetryclient.OperationErrorCategory,
	code telemetryclient.OperationErrorCode,
) {
	if err == nil {
		return telemetryclient.OperationOutcomeSuccess, "", ""
	}

	switch {
	case stderrors.Is(err, context.DeadlineExceeded):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryTimeout,
			telemetryclient.OperationErrorCodeTimeout
	case stderrors.Is(err, coreerrors.ErrInvalidSpec),
		stderrors.Is(err, coreerrors.ErrInvalidRequestParameters),
		stderrors.Is(err, coreerrors.ErrCannotParseSpec),
		stderrors.Is(err, coreerrors.ErrInaccessiblePath):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryValidation,
			telemetryclient.OperationErrorCodeInvalidPayload
	case stderrors.Is(err, coreerrors.ErrInvalidCursor):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryValidation,
			telemetryclient.OperationErrorCodeInvalidPageTraversal
	case stderrors.Is(err, coreerrors.ErrEntityPrefixAmbiguous),
		stderrors.Is(err, coreerrors.ErrExceededTestsLimit):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryValidation,
			telemetryclient.OperationErrorCodeTooManyResults
	case stderrors.Is(err, coreerrors.ErrEntityNotFound):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryNotFound,
			telemetryclient.OperationErrorCodeResourceNotFound
	case stderrors.Is(err, coreerrors.ErrEntityAlreadyExists):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryConflict,
			telemetryclient.OperationErrorCodeResourceAlreadyExists
	case stderrors.Is(err, coreerrors.ErrEntityConflict):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryConflict,
			telemetryclient.OperationErrorCodeResourceConflict
	default:
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryUnknown,
			telemetryclient.OperationErrorCodeUnknownError
	}
}
