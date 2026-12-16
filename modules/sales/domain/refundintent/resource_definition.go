package refundintent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "refund_intents"

var ResourceDefinition = metadata.BaseResource("RefundIntent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"order_id":                metadata.UUIDField("OrderID", "order_id", false),
	"return_authorization_id": metadata.UUIDField("ReturnAuthorizationID", "return_authorization_id", true),
	"capture_id":              metadata.UUIDField("CaptureID", "capture_id", false),
	"amount_minor":            metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":           metadata.StringField("CurrencyCode", "currency_code", ""),
	"reason_code":             metadata.StringField("ReasonCode", "reason_code", ""),
	"status":                  metadata.EnumField("Status", "status", []string{"requested", "accepted", "succeeded", "failed", "unknown", "reconciliation_required"}),
	"payment_refund_id":       metadata.UUIDField("PaymentRefundID", "payment_refund_id", true),
})
