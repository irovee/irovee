package payment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payments"

var ResourceDefinition = metadata.BaseResource("Payment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"store_id":       metadata.StringField("StoreID", "store_id", ""),
	"order_id":       metadata.StringField("OrderID", "order_id", ""),
	"gateway":        metadata.StringField("Gateway", "gateway", ""),
	"transaction_id": metadata.NullableStringField("TransactionID", "transaction_id"),
	"amount_cents":   metadata.BigIntField("AmountCents", "amount_cents", false),
	"currency_code":  metadata.StringField("CurrencyCode", "currency_code", ""),
	"status":         metadata.StringField("Status", "status", ""),
	"failure_reason": metadata.TextField("FailureReason", "failure_reason"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"authorized_at":  metadata.NullableTimeField("AuthorizedAt", "authorized_at"),
	"captured_at":    metadata.NullableTimeField("CapturedAt", "captured_at"),
})
