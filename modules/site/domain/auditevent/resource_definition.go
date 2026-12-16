package auditevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "audit_events"

var ResourceDefinition = metadata.BaseResource("AuditEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"actor_id":         metadata.NullableStringField("ActorID", "actor_id"),
	"event_type":       metadata.StringField("EventType", "event_type", ""),
	"occurred_at":      metadata.TimeField("OccurredAt", "occurred_at"),
	"payload":          metadata.JSONField("Payload", "payload"),
	"request_id":       metadata.NullableStringField("RequestID", "request_id"),
	"site_id":          metadata.NullableStringField("SiteID", "site_id"),
	"theme_id":         metadata.NullableStringField("ThemeID", "theme_id"),
	"theme_version_id": metadata.NullableStringField("ThemeVersionID", "theme_version_id"),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
})
