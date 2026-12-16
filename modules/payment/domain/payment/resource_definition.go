package payment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payments"

var ResourceDefinition = metadata.BaseResource("Payment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"intent_id":               metadata.NullableStringField("IntentID", "intent_id"),
	"provider_account_id":     metadata.NullableStringField("ProviderAccountID", "provider_account_id"),
	"provider_account_code":   metadata.EnumField("ProviderAccountCode", "provider_account_code", []string{"cash_manual", "bank_transfer_manual"}),
	"provider_payment_id":     metadata.NullableStringField("ProviderPaymentID", "provider_payment_id"),
	"status":                  metadata.StringField("Status", "status", ""),
	"amount_minor":            metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency":                metadata.StringField("Currency", "currency", ""),
	"captured_amount_minor":   metadata.BigIntField("CapturedAmountMinor", "captured_amount_minor", false),
	"refunded_amount_minor":   metadata.BigIntField("RefundedAmountMinor", "refunded_amount_minor", false),
	"provider_correlation_id": metadata.NullableStringField("ProviderCorrelationID", "provider_correlation_id"),
	"provider_order_id":       metadata.NullableStringField("ProviderOrderID", "provider_order_id"),
})
