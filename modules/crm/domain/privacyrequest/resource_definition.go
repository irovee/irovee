package privacyrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "privacy_requests"

var ResourceDefinition = metadata.BaseResource("PrivacyRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"completed_at":         metadata.NullableTimeField("CompletedAt", "completed_at"),
	"contact_id":           metadata.StringField("ContactID", "contact_id", ""),
	"legal_hold":           metadata.BoolField("LegalHold", "legal_hold", "false"),
	"reason":               metadata.TextField("Reason", "reason"),
	"request_type":         metadata.EnumField("RequestType", "request_type", []string{"access", "export", "correct", "erase", "restrict"}),
	"requested_at":         metadata.TimeField("RequestedAt", "requested_at"),
	"requested_by":         metadata.UUIDField("RequestedBy", "requested_by", false),
	"result_json":          metadata.JSONField("ResultJson", "result_json"),
	"revision":             metadata.BigIntField("Revision", "revision", false),
	"status":               metadata.EnumField("Status", "status", []string{"pending", "approval_pending", "approved", "processing", "completed", "rejected", "failed", "cancelled"}),
	"workflow_instance_id": metadata.NullableStringField("WorkflowInstanceID", "workflow_instance_id"),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":      metadata.UUIDField("OrganizationID", "organization_id", false),
})
