package domainevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "domain_events"

var ResourceDefinition = metadata.BaseResource("DomainEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"actor_ref":            metadata.UUIDField("ActorRef", "actor_ref", false),
	"aggregate_id":         metadata.UUIDField("AggregateID", "aggregate_id", false),
	"aggregate_type":       metadata.StringField("AggregateType", "aggregate_type", ""),
	"aggregate_version":    metadata.BigIntField("AggregateVersion", "aggregate_version", false),
	"causation_id":         metadata.UUIDField("CausationID", "causation_id", true),
	"content_hash":         metadata.StringField("ContentHash", "content_hash", ""),
	"correlation_id":       metadata.UUIDField("CorrelationID", "correlation_id", false),
	"event_type":           metadata.StringField("EventType", "event_type", ""),
	"legal_hold_reference": metadata.NullableStringField("LegalHoldReference", "legal_hold_reference"),
	"occurred_at":          metadata.TimeField("OccurredAt", "occurred_at"),
	"payload":              metadata.JSONField("Payload", "payload"),
	"retention_reference":  metadata.StringField("RetentionReference", "retention_reference", ""),
	"schema_version":       metadata.IntField("SchemaVersion", "schema_version", ""),
	"source_event_id":      metadata.UUIDField("SourceEventID", "source_event_id", false),
	"supersedes_record_id": metadata.UUIDField("SupersedesRecordID", "supersedes_record_id", true),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
})
