package settlementline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "settlement_lines"

var ResourceDefinition = metadata.BaseResource("SettlementLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"settlement_id":    metadata.StringField("SettlementID", "settlement_id", ""),
	"payment_id":       metadata.NullableStringField("PaymentID", "payment_id"),
	"refund_id":        metadata.NullableStringField("RefundID", "refund_id"),
	"amount_minor":     metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency":         metadata.StringField("Currency", "currency", ""),
	"match_status":     metadata.StringField("MatchStatus", "match_status", ""),
	"provider_line_id": metadata.NullableStringField("ProviderLineID", "provider_line_id"),
})
