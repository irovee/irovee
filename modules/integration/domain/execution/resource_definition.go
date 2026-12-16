package execution

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "executions"

var ResourceDefinition = metadata.BaseResource("Execution", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"attempt_count":   metadata.IntField("AttemptCount", "attempt_count", "0"),
	"connection_id":   metadata.UUIDField("ConnectionID", "connection_id", false),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"operation":       metadata.StringField("Operation", "operation", ""),
	"request_json":    metadata.JSONField("RequestJson", "request_json"),
	"response_json":   metadata.JSONField("ResponseJson", "response_json"),
	"status":          metadata.EnumField("Status", "status", []string{"queued", "running", "succeeded", "failed", "dead_lettered"}),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
