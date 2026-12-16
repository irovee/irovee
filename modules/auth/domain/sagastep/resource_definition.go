package sagastep

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "saga_steps"

var ResourceDefinition = metadata.BaseResource("SagaStep", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"run_id":               metadata.UUIDField("RunID", "run_id", false),
	"step_index":           metadata.IntField("StepIndex", "step_index", ""),
	"step_key":             metadata.StringField("StepKey", "step_key", ""),
	"handler":              metadata.StringField("Handler", "handler", ""),
	"compensates":          metadata.BoolField("Compensates", "compensates", "false"),
	"max_attempts":         metadata.IntField("MaxAttempts", "max_attempts", "8"),
	"timeout_nanos":        metadata.BigIntField("TimeoutNanos", "timeout_nanos", false),
	"retry_backoff":        metadata.JSONField("RetryBackoff", "retry_backoff"),
	"status":               metadata.StringField("Status", "status", ""),
	"work_kind":            metadata.StringField("WorkKind", "work_kind", ""),
	"attempt":              metadata.IntField("Attempt", "attempt", "0"),
	"output":               metadata.JSONField("Output", "output"),
	"signal":               metadata.JSONField("Signal", "signal"),
	"wait_key":             metadata.StringField("WaitKey", "wait_key", ""),
	"lease_owner":          metadata.StringField("LeaseOwner", "lease_owner", ""),
	"lease_until":          metadata.NullableTimeField("LeaseUntil", "lease_until"),
	"available_at":         metadata.TimeField("AvailableAt", "available_at"),
	"error_code":           metadata.StringField("ErrorCode", "error_code", ""),
	"error_message":        metadata.StringField("ErrorMessage", "error_message", ""),
	"wait_correlation_key": metadata.StringField("WaitCorrelationKey", "wait_correlation_key", ""),
	"wait_event_type":      metadata.StringField("WaitEventType", "wait_event_type", ""),
	"wait_event_version":   metadata.IntField("WaitEventVersion", "wait_event_version", "0"),
	"wait_expected_digest": metadata.StringField("WaitExpectedDigest", "wait_expected_digest", ""),
	"wait_deadline":        metadata.NullableTimeField("WaitDeadline", "wait_deadline"),
	"wait_checkpoint":      metadata.JSONField("WaitCheckpoint", "wait_checkpoint"),
})
