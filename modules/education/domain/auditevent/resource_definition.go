package auditevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "audit_events"

var ResourceDefinition = metadata.BaseResource("AuditEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"actor_id":      metadata.NullableStringField("ActorID", "actor_id"),
	"request_id":    metadata.NullableStringField("RequestID", "request_id"),
	"action":        metadata.StringField("Action", "action", ""),
	"target_type":   metadata.StringField("TargetType", "target_type", ""),
	"target_id":     metadata.StringField("TargetID", "target_id", ""),
	"from_status":   metadata.NullableStringField("FromStatus", "from_status"),
	"to_status":     metadata.NullableStringField("ToStatus", "to_status"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
})
