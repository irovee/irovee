package operationevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "operation_events"

var ResourceDefinition = metadata.BaseResource("OperationEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"event_type":    metadata.StringField("EventType", "event_type", ""),
	"event_version": metadata.IntField("EventVersion", "event_version", ""),
	"aggregate_id":  metadata.UUIDField("AggregateID", "aggregate_id", false),
	"envelope_json": metadata.JSONField("EnvelopeJson", "envelope_json"),
	"event_digest":  metadata.StringField("EventDigest", "event_digest", ""),
	"occurred_at":   metadata.TimeField("OccurredAt", "occurred_at"),
	"actor_id":      metadata.UUIDField("ActorID", "actor_id", false),
})
