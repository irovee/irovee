package transaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transactions"

var ResourceDefinition = metadata.BaseResource("Transaction", TableName, map[string]metadata.FieldDefinition{
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":         metadata.LegacyTenantField(false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"order_id":          metadata.NullableStringField("OrderID", "order_id"),
	"payment_id":        metadata.NullableStringField("PaymentID", "payment_id"),
	"payment_method_id": metadata.NullableStringField("PaymentMethodID", "payment_method_id"),
	"gateway":           metadata.StringField("Gateway", "gateway", ""),
	"type":              metadata.StringField("Type", "type", ""),
	"amount_cents":      metadata.BigIntField("AmountCents", "amount_cents", false),
	"currency_code":     metadata.StringField("CurrencyCode", "currency_code", ""),
	"status":            metadata.StringField("Status", "status", ""),
	"external_ref":      metadata.NullableStringField("ExternalRef", "external_ref"),
	"processed_at":      metadata.NullableTimeField("ProcessedAt", "processed_at"),
	"failure_reason":    metadata.TextField("FailureReason", "failure_reason"),
})
