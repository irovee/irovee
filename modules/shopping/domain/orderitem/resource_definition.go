package orderitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_items"

var ResourceDefinition = metadata.BaseResource("OrderItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"order_id":          metadata.StringField("OrderID", "order_id", ""),
	"product_id":        metadata.StringField("ProductID", "product_id", ""),
	"variant_id":        metadata.NullableStringField("VariantID", "variant_id"),
	"title":             metadata.StringField("Title", "title", ""),
	"sku":               metadata.NullableStringField("Sku", "sku"),
	"price_cents":       metadata.BigIntField("PriceCents", "price_cents", false),
	"quantity":          metadata.BigIntField("Quantity", "quantity", false),
	"discount_cents":    metadata.BigIntField("DiscountCents", "discount_cents", false),
	"tax_cents":         metadata.BigIntField("TaxCents", "tax_cents", false),
	"line_total_cents":  metadata.BigIntField("LineTotalCents", "line_total_cents", false),
	"fulfillment_state": metadata.StringField("FulfillmentState", "fulfillment_state", ""),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
})
