package quote

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quotes"

var ResourceDefinition = metadata.BaseResource("Quote", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"quote_number":  metadata.StringField("QuoteNumber", "quote_number", ""),
	"customer_ref":  metadata.StringField("CustomerRef", "customer_ref", ""),
	"currency_code": metadata.StringField("CurrencyCode", "currency_code", ""),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "published", "accepted", "expired", "rejected", "cancelled"}),
	"valid_until":   metadata.NullableTimeField("ValidUntil", "valid_until"),
	"total_amount":  metadata.NumericField("TotalAmount", "total_amount", false),
	"version":       metadata.BigIntField("Version", "version", false),
})
