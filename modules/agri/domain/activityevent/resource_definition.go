package activityevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "activity_events"

var ResourceDefinition = metadata.BaseResource("ActivityEvent", TableName, map[string]metadata.FieldDefinition{
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":          metadata.LegacyTenantField(false),
	"resource_type":      metadata.StringField("ResourceType", "resource_type", ""),
	"resource_id":        metadata.StringField("ResourceID", "resource_id", ""),
	"event_type":         metadata.StringField("EventType", "event_type", ""),
	"actor_id":           metadata.NullableStringField("ActorID", "actor_id"),
	"occurred_at":        metadata.TimeField("OccurredAt", "occurred_at"),
	"details_json":       metadata.JSONField("DetailsJson", "details_json"),
	"event_key":          metadata.NullableStringField("EventKey", "event_key"),
	"action":             metadata.NullableStringField("Action", "action"),
	"source_entity_type": metadata.NullableStringField("SourceEntityType", "source_entity_type"),
	"source_entity_id":   metadata.NullableStringField("SourceEntityID", "source_entity_id"),
	"payload_json":       metadata.JSONField("PayloadJson", "payload_json"),
	"diagnostics_json":   metadata.JSONField("DiagnosticsJson", "diagnostics_json"),
})
