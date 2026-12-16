package incidenttimelineevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "incident_timeline_events"

var ResourceDefinition = metadata.BaseResource("IncidentTimelineEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"actor_id":      metadata.UUIDField("ActorID", "actor_id", true),
	"event_at":      metadata.TimeField("EventAt", "event_at"),
	"event_type":    metadata.StringField("EventType", "event_type", ""),
	"incident_id":   metadata.UUIDField("IncidentID", "incident_id", false),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
