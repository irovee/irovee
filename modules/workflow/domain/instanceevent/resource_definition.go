package instanceevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "instance_events"

var ResourceDefinition = metadata.BaseResource("InstanceEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"instance_id":       metadata.StringField("InstanceID", "instance_id", ""),
	"sequence":          metadata.BigIntField("Sequence", "sequence", false),
	"event_name":        metadata.StringField("EventName", "event_name", ""),
	"schema_version":    metadata.IntField("SchemaVersion", "schema_version", ""),
	"aggregate_version": metadata.BigIntField("AggregateVersion", "aggregate_version", false),
	"correlation_id":    metadata.UUIDField("CorrelationID", "correlation_id", false),
	"causation_id":      metadata.UUIDField("CausationID", "causation_id", false),
	"actor_ref":         metadata.StringField("ActorRef", "actor_ref", ""),
	"payload_json":      metadata.JSONField("PayloadJson", "payload_json"),
	"occurred_at":       metadata.TimeField("OccurredAt", "occurred_at"),
})
