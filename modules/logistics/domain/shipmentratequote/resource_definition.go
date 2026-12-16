package shipmentratequote

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_rate_quotes"

var ResourceDefinition = metadata.BaseResource("ShipmentRateQuote", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"demand_id":          metadata.UUIDField("DemandID", "demand_id", false),
	"carrier_service_id": metadata.UUIDField("CarrierServiceID", "carrier_service_id", false),
	"amount_minor":       metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":  metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"quote_digest":       metadata.StringField("QuoteDigest", "quote_digest", ""),
	"status":             metadata.EnumField("Status", "status", []string{"selected", "expired", "superseded"}),
	"quoted_at":          metadata.TimeField("QuotedAt", "quoted_at"),
	"expires_at":         metadata.TimeField("ExpiresAt", "expires_at"),
})
