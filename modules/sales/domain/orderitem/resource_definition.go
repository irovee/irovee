package orderitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_items"

var ResourceDefinition = metadata.BaseResource("OrderItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"discount_cents":    metadata.BigIntField("DiscountCents", "discount_cents", false),
	"fulfillment_state": metadata.StringField("FulfillmentState", "fulfillment_state", ""),
	"line_total_cents":  metadata.BigIntField("LineTotalCents", "line_total_cents", false),
	"order_id":          metadata.UUIDField("OrderID", "order_id", false),
	"price_cents":       metadata.BigIntField("PriceCents", "price_cents", false),
	"product_id":        metadata.StringField("ProductID", "product_id", ""),
	"quantity":          metadata.BigIntField("Quantity", "quantity", false),
	"sku":               metadata.NullableStringField("Sku", "sku"),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"tax_cents":         metadata.BigIntField("TaxCents", "tax_cents", false),
	"title":             metadata.StringField("Title", "title", ""),
	"variant_id":        metadata.NullableStringField("VariantID", "variant_id"),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
})
