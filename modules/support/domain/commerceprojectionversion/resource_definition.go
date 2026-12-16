package commerceprojectionversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_projection_versions"

var ResourceDefinition = metadata.BaseResource("CommerceProjectionVersion", TableName, map[string]metadata.FieldDefinition{
	"source_event_id":        metadata.UUIDField("SourceEventID", "source_event_id", false),
	"tenant_id":              metadata.LegacyTenantField(false),
	"kind":                   metadata.TextField("Kind", "kind"),
	"resource_ref":           metadata.TextField("ResourceRef", "resource_ref"),
	"order_id":               metadata.UUIDField("OrderID", "order_id", true),
	"producer_version":       metadata.BigIntField("ProducerVersion", "producer_version", false),
	"status":                 metadata.TextField("Status", "status"),
	"amount_minor":           metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":          metadata.NullableStringField("CurrencyCode", "currency_code"),
	"currency_exponent":      metadata.IntField("CurrencyExponent", "currency_exponent", "0"),
	"manual_action_required": metadata.BoolField("ManualActionRequired", "manual_action_required", "false"),
	"document_ref":           metadata.TextField("DocumentRef", "document_ref"),
	"evidence_digest":        metadata.TextField("EvidenceDigest", "evidence_digest"),
	"normalized_json":        metadata.JSONField("NormalizedJson", "normalized_json"),
	"occurred_at":            metadata.TimeField("OccurredAt", "occurred_at"),
	"recorded_at":            metadata.TimeField("RecordedAt", "recorded_at"),
})
