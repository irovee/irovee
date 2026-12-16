package workflowevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "workflow_events"

var ResourceDefinition = metadata.BaseResource("WorkflowEvent", TableName, map[string]metadata.FieldDefinition{
	"legacy_id":              metadata.BigIntField("LegacyID", "legacy_id", true),
	"tenant_id":              metadata.LegacyTenantField(false),
	"resource_type":          metadata.StringField("ResourceType", "resource_type", ""),
	"resource_id":            metadata.StringField("ResourceID", "resource_id", ""),
	"event_type":             metadata.StringField("EventType", "event_type", ""),
	"previous_status":        metadata.NullableStringField("PreviousStatus", "previous_status"),
	"new_status":             metadata.NullableStringField("NewStatus", "new_status"),
	"actor_id":               metadata.NullableStringField("ActorID", "actor_id"),
	"owner_event_id":         metadata.NullableStringField("OwnerEventID", "owner_event_id"),
	"request_id":             metadata.NullableStringField("RequestID", "request_id"),
	"request_digest":         metadata.NullableStringField("RequestDigest", "request_digest"),
	"idempotency_key_digest": metadata.NullableStringField("IdempotencyKeyDigest", "idempotency_key_digest"),
	"owner_fact_digest":      metadata.NullableStringField("OwnerFactDigest", "owner_fact_digest"),
	"payload_digest":         metadata.NullableStringField("PayloadDigest", "payload_digest"),
	"metadata_json":          metadata.JSONField("MetadataJson", "metadata_json"),
})
