package commercesourcefact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_source_facts"

var ResourceDefinition = metadata.BaseResource("CommerceSourceFact", TableName, map[string]metadata.FieldDefinition{
	"event_id":         metadata.UUIDField("EventID", "event_id", false),
	"tenant_id":        metadata.LegacyTenantField(false),
	"source_module":    metadata.TextField("SourceModule", "source_module"),
	"event_type":       metadata.TextField("EventType", "event_type"),
	"event_version":    metadata.IntField("EventVersion", "event_version", ""),
	"aggregate_kind":   metadata.TextField("AggregateKind", "aggregate_kind"),
	"aggregate_ref":    metadata.TextField("AggregateRef", "aggregate_ref"),
	"producer_version": metadata.BigIntField("ProducerVersion", "producer_version", false),
	"order_id":         metadata.UUIDField("OrderID", "order_id", true),
	"correlation_id":   metadata.UUIDField("CorrelationID", "correlation_id", true),
	"causation_id":     metadata.UUIDField("CausationID", "causation_id", true),
	"envelope_digest":  metadata.TextField("EnvelopeDigest", "envelope_digest"),
	"payload_digest":   metadata.TextField("PayloadDigest", "payload_digest"),
	"normalized_json":  metadata.JSONField("NormalizedJson", "normalized_json"),
	"occurred_at":      metadata.TimeField("OccurredAt", "occurred_at"),
	"recorded_at":      metadata.TimeField("RecordedAt", "recorded_at"),
})
