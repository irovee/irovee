package employmentactionbatche

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employment_action_batches"

var ResourceDefinition = metadata.BaseResource("EmploymentActionBatche", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"action_type_id":       metadata.UUIDField("ActionTypeID", "action_type_id", false),
	"approved_at":          metadata.NullableTimeField("ApprovedAt", "approved_at"),
	"approved_by":          metadata.UUIDField("ApprovedBy", "approved_by", true),
	"comments":             metadata.TextField("Comments", "comments"),
	"completed_at":         metadata.NullableTimeField("CompletedAt", "completed_at"),
	"effective_date":       metadata.TimeField("EffectiveDate", "effective_date"),
	"idempotency_key":      metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"reason_id":            metadata.UUIDField("ReasonID", "reason_id", true),
	"requested_at":         metadata.TimeField("RequestedAt", "requested_at"),
	"requested_by":         metadata.UUIDField("RequestedBy", "requested_by", false),
	"status":               metadata.EnumField("Status", "status", []string{"DRAFT", "PENDING_APPROVAL", "APPROVED", "REJECTED", "PROCESSING", "COMPLETED", "PARTIALLY_FAILED", "CANCELLED", "FAILED"}),
	"version":              metadata.BigIntField("Version", "version", false),
	"workflow_instance_id": metadata.UUIDField("WorkflowInstanceID", "workflow_instance_id", true),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
