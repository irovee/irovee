package leaverequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "leave_requests"

var ResourceDefinition = metadata.BaseResource("LeaveRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"code":                 metadata.StringField("Code", "code", ""),
	"description":          metadata.TextField("Description", "description"),
	"effective_at":         metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"metadata_json":        metadata.JSONField("MetadataJson", "metadata_json"),
	"name":                 metadata.StringField("Name", "name", ""),
	"status":               metadata.EnumField("Status", "status", []string{"requested", "pending_approval", "approved", "rejected", "cancelled"}),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
	"decision_note":        metadata.TextField("DecisionNote", "decision_note"),
	"ends_at":              metadata.TimeField("EndsAt", "ends_at"),
	"leave_type_id":        metadata.StringField("LeaveTypeID", "leave_type_id", ""),
	"person_id":            metadata.StringField("PersonID", "person_id", ""),
	"reason":               metadata.TextField("Reason", "reason"),
	"requested_minutes":    metadata.IntField("RequestedMinutes", "requested_minutes", ""),
	"starts_at":            metadata.TimeField("StartsAt", "starts_at"),
	"workflow_instance_id": metadata.NullableStringField("WorkflowInstanceID", "workflow_instance_id"),
})
