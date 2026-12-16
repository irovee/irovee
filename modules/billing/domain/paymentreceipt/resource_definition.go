package paymentreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_receipts"

var ResourceDefinition = metadata.BaseResource("PaymentReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"amount":                   metadata.NumericField("Amount", "amount", false),
	"capture_id":               metadata.UUIDField("CaptureID", "capture_id", false),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"payment_event_receipt_id": metadata.UUIDField("PaymentEventReceiptID", "payment_event_receipt_id", false),
	"payment_id":               metadata.UUIDField("PaymentID", "payment_id", false),
	"received_at":              metadata.TimeField("ReceivedAt", "received_at"),
	"status":                   metadata.EnumField("Status", "status", []string{"received", "partially_applied", "applied", "reconciliation_required"}),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"payment_event_id":         metadata.UUIDField("PaymentEventID", "payment_event_id", true),
	"billing_account_id":       metadata.UUIDField("BillingAccountID", "billing_account_id", true),
	"amount_minor":             metadata.BigIntField("AmountMinor", "amount_minor", true),
	"provider_status":          metadata.NullableStringField("ProviderStatus", "provider_status"),
	"payload_hash":             metadata.NullableStringField("PayloadHash", "payload_hash"),
})
