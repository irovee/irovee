package decisionevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "decision_events"

var ResourceDefinition = metadata.BaseResource("DecisionEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"event_type":     metadata.StringField("EventType", "event_type", ""),
	"event_version":  metadata.IntField("EventVersion", "event_version", ""),
	"aggregate_id":   metadata.StringField("AggregateID", "aggregate_id", ""),
	"payload":        metadata.JSONField("Payload", "payload"),
	"content_sha256": metadata.StringField("ContentSha256", "content_sha256", ""),
	"occurred_at":    metadata.TimeField("OccurredAt", "occurred_at"),
	"actor_id":       metadata.UUIDField("ActorID", "actor_id", false),
})
