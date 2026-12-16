package pendingaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "pending_actions"

var ResourceDefinition = metadata.BaseResource("PendingAction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"action":               metadata.StringField("Action", "action", ""),
	"applied_at":           metadata.NullableTimeField("AppliedAt", "applied_at"),
	"idempotency_key":      metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"payload_json":         metadata.JSONField("PayloadJson", "payload_json"),
	"requested_by":         metadata.UUIDField("RequestedBy", "requested_by", false),
	"revision":             metadata.BigIntField("Revision", "revision", false),
	"status":               metadata.EnumField("Status", "status", []string{"pending", "approved", "rejected", "applying", "applied", "failed", "cancelled"}),
	"subject_id":           metadata.StringField("SubjectID", "subject_id", ""),
	"subject_resource":     metadata.StringField("SubjectResource", "subject_resource", ""),
	"workflow_instance_id": metadata.NullableStringField("WorkflowInstanceID", "workflow_instance_id"),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":      metadata.UUIDField("OrganizationID", "organization_id", false),
})
