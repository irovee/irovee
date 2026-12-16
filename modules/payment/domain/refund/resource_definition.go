package refund

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "refunds"

var ResourceDefinition = metadata.BaseResource("Refund", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"payment_id":              metadata.StringField("PaymentID", "payment_id", ""),
	"provider_account_id":     metadata.NullableStringField("ProviderAccountID", "provider_account_id"),
	"provider_account_code":   metadata.EnumField("ProviderAccountCode", "provider_account_code", []string{"cash_manual", "bank_transfer_manual"}),
	"provider_refund_id":      metadata.NullableStringField("ProviderRefundID", "provider_refund_id"),
	"status":                  metadata.StringField("Status", "status", ""),
	"amount_minor":            metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency":                metadata.StringField("Currency", "currency", ""),
	"reason":                  metadata.NullableStringField("Reason", "reason"),
	"provider_correlation_id": metadata.NullableStringField("ProviderCorrelationID", "provider_correlation_id"),
})
