package auditevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "audit_events"

var ResourceDefinition = metadata.BaseResource("AuditEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"actor_id":      metadata.UUIDField("ActorID", "actor_id", false),
	"changes_json":  metadata.JSONField("ChangesJson", "changes_json"),
	"event_type":    metadata.StringField("EventType", "event_type", ""),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"occurred_at":   metadata.TimeField("OccurredAt", "occurred_at"),
	"request_id":    metadata.NullableStringField("RequestID", "request_id"),
	"subject_id":    metadata.StringField("SubjectID", "subject_id", ""),
	"subject_type":  metadata.StringField("SubjectType", "subject_type", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
