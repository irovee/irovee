package paymentreference

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_references"

var ResourceDefinition = metadata.BaseResource("PaymentReference", TableName, map[string]metadata.FieldDefinition{
	"created_by":             metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":             metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":              metadata.LegacyTenantField(false),
	"store_id":               metadata.StringField("StoreID", "store_id", ""),
	"payment_intent_id":      metadata.StringField("PaymentIntentID", "payment_intent_id", ""),
	"payment_provider":       metadata.StringField("PaymentProvider", "payment_provider", ""),
	"status":                 metadata.EnumField("Status", "status", []string{"pending", "authorized", "paid", "failed", "voided", "partially_refunded", "refunded"}),
	"amount_cents":           metadata.BigIntField("AmountCents", "amount_cents", false),
	"currency_code":          metadata.StringField("CurrencyCode", "currency_code", ""),
	"authorized_at":          metadata.NullableTimeField("AuthorizedAt", "authorized_at"),
	"paid_at":                metadata.NullableTimeField("PaidAt", "paid_at"),
	"refunded_at":            metadata.NullableTimeField("RefundedAt", "refunded_at"),
	"last_event_id":          metadata.NullableStringField("LastEventID", "last_event_id"),
	"last_provider_sequence": metadata.BigIntField("LastProviderSequence", "last_provider_sequence", false),
	"metadata":               metadata.JSONField("Metadata", "metadata"),
})
