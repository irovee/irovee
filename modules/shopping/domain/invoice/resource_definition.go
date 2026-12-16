package invoice

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "invoices"

var ResourceDefinition = metadata.BaseResource("Invoice", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"store_id":       metadata.StringField("StoreID", "store_id", ""),
	"order_id":       metadata.NullableStringField("OrderID", "order_id"),
	"number":         metadata.StringField("Number", "number", ""),
	"currency_code":  metadata.StringField("CurrencyCode", "currency_code", ""),
	"subtotal_cents": metadata.BigIntField("SubtotalCents", "subtotal_cents", false),
	"tax_cents":      metadata.BigIntField("TaxCents", "tax_cents", false),
	"discount_cents": metadata.BigIntField("DiscountCents", "discount_cents", false),
	"total_cents":    metadata.BigIntField("TotalCents", "total_cents", false),
	"status":         metadata.StringField("Status", "status", ""),
	"external_ref":   metadata.NullableStringField("ExternalRef", "external_ref"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"issued_at":      metadata.NullableTimeField("IssuedAt", "issued_at"),
	"due_at":         metadata.NullableTimeField("DueAt", "due_at"),
	"paid_at":        metadata.NullableTimeField("PaidAt", "paid_at"),
})
