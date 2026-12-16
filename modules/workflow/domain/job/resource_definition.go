package job

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "jobs"

var ResourceDefinition = metadata.BaseResource("Job", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"instance_id":     metadata.StringField("InstanceID", "instance_id", ""),
	"token_id":        metadata.NullableStringField("TokenID", "token_id"),
	"node_id":         metadata.StringField("NodeID", "node_id", ""),
	"job_type":        metadata.StringField("JobType", "job_type", ""),
	"connector_key":   metadata.NullableStringField("ConnectorKey", "connector_key"),
	"status":          metadata.StringField("Status", "status", ""),
	"payload":         metadata.JSONField("Payload", "payload"),
	"result":          metadata.JSONField("Result", "result"),
	"attempt":         metadata.IntField("Attempt", "attempt", "0"),
	"max_attempts":    metadata.IntField("MaxAttempts", "max_attempts", "5"),
	"available_at":    metadata.TimeField("AvailableAt", "available_at"),
	"lease_owner":     metadata.NullableStringField("LeaseOwner", "lease_owner"),
	"lease_until":     metadata.NullableTimeField("LeaseUntil", "lease_until"),
	"last_error":      metadata.TextField("LastError", "last_error"),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"completed_at":    metadata.NullableTimeField("CompletedAt", "completed_at"),
})
