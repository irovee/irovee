package operation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "operations"

var ResourceDefinition = metadata.BaseResource("Operation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"app_id":              metadata.StringField("AppID", "app_id", ""),
	"operation_type":      metadata.StringField("OperationType", "operation_type", ""),
	"record_id":           metadata.NullableStringField("RecordID", "record_id"),
	"state":               metadata.EnumField("State", "state", []string{"pending", "running", "succeeded", "failed", "cancelled"}),
	"request_json":        metadata.JSONField("RequestJson", "request_json"),
	"result_json":         metadata.JSONField("ResultJson", "result_json"),
	"error_code":          metadata.NullableStringField("ErrorCode", "error_code"),
	"attempts":            metadata.IntField("Attempts", "attempts", "0"),
	"resource_type":       metadata.NullableStringField("ResourceType", "resource_type"),
	"resource_id":         metadata.NullableStringField("ResourceID", "resource_id"),
	"correlation_id":      metadata.NullableStringField("CorrelationID", "correlation_id"),
	"idempotency_key":     metadata.NullableStringField("IdempotencyKey", "idempotency_key"),
	"progress":            metadata.IntField("Progress", "progress", "0"),
	"retryable":           metadata.BoolField("Retryable", "retryable", "true"),
	"max_attempts":        metadata.IntField("MaxAttempts", "max_attempts", "5"),
	"next_retry_at":       metadata.NullableTimeField("NextRetryAt", "next_retry_at"),
	"job_id":              metadata.NullableStringField("JobID", "job_id"),
	"retry_of":            metadata.NullableStringField("RetryOf", "retry_of"),
	"environment_key":     metadata.StringField("EnvironmentKey", "environment_key", ""),
	"lease_owner":         metadata.NullableStringField("LeaseOwner", "lease_owner"),
	"lease_until":         metadata.NullableTimeField("LeaseUntil", "lease_until"),
	"heartbeat_at":        metadata.NullableTimeField("HeartbeatAt", "heartbeat_at"),
	"checkpoint_json":     metadata.JSONField("CheckpointJson", "checkpoint_json"),
	"cancel_requested_at": metadata.NullableTimeField("CancelRequestedAt", "cancel_requested_at"),
	"error_message":       metadata.NullableStringField("ErrorMessage", "error_message"),
})
