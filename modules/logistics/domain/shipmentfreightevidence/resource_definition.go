package shipmentfreightevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_freight_evidence"

var ResourceDefinition = metadata.BaseResource("ShipmentFreightEvidence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"shipment_id":        metadata.UUIDField("ShipmentID", "shipment_id", false),
	"evidence_type":      metadata.EnumField("EvidenceType", "evidence_type", []string{"quote", "provider_charge", "adjustment", "confirmed"}),
	"amount_minor":       metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":  metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"evidence_digest":    metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"provider_reference": metadata.NullableStringField("ProviderReference", "provider_reference"),
	"occurred_at":        metadata.TimeField("OccurredAt", "occurred_at"),
})
