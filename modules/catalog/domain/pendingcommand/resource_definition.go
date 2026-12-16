package pendingcommand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "pending_commands"

var ResourceDefinition = metadata.BaseResource("PendingCommand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"aggregate_id":         metadata.UUIDField("AggregateID", "aggregate_id", false),
	"aggregate_type":       metadata.StringField("AggregateType", "aggregate_type", ""),
	"attempt_count":        metadata.IntField("AttemptCount", "attempt_count", "0"),
	"command_type":         metadata.StringField("CommandType", "command_type", ""),
	"idempotency_key":      metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"last_error_code":      metadata.NullableStringField("LastErrorCode", "last_error_code"),
	"request_hash":         metadata.StringField("RequestHash", "request_hash", ""),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"status":               metadata.EnumField("Status", "status", []string{"reserved", "waiting_approval", "approved", "rejected", "completed", "failed", "expired"}),
	"workflow_instance_id": metadata.UUIDField("WorkflowInstanceID", "workflow_instance_id", true),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
