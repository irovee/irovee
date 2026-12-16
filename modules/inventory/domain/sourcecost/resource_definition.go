package sourcecost

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "source_costs"

var ResourceDefinition = metadata.BaseResource("SourceCost", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"movement_id":       metadata.UUIDField("MovementID", "movement_id", false),
	"item_binding_id":   metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"source_type":       metadata.StringField("SourceType", "source_type", ""),
	"source_id":         metadata.UUIDField("SourceID", "source_id", false),
	"source_version":    metadata.BigIntField("SourceVersion", "source_version", false),
	"amount_minor":      metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":     metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent": metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"evidence_digest":   metadata.StringField("EvidenceDigest", "evidence_digest", ""),
})
