package cart

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "carts"

var ResourceDefinition = metadata.BaseResource("Cart", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	"store_id":  metadata.StringField("StoreID", "store_id", ""),
	// legacy: carried-over customer_id (descriptor/reference, not a scope discriminator).
	"customer_id":       metadata.LegacyCarried(metadata.NullableStringField("CustomerID", "customer_id")),
	"email":             metadata.NullableStringField("Email", "email"),
	"status":            metadata.StringField("Status", "status", ""),
	"currency_code":     metadata.StringField("CurrencyCode", "currency_code", ""),
	"subtotal_cents":    metadata.BigIntField("SubtotalCents", "subtotal_cents", false),
	"discount_cents":    metadata.BigIntField("DiscountCents", "discount_cents", false),
	"tax_cents":         metadata.BigIntField("TaxCents", "tax_cents", false),
	"shipping_cents":    metadata.BigIntField("ShippingCents", "shipping_cents", false),
	"total_cents":       metadata.BigIntField("TotalCents", "total_cents", false),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"source_channel_id": metadata.NullableStringField("SourceChannelID", "source_channel_id"),
})
