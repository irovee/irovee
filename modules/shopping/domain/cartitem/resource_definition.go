package cartitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cart_items"

var ResourceDefinition = metadata.BaseResource("CartItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"cart_id":           metadata.StringField("CartID", "cart_id", ""),
	"product_id":        metadata.StringField("ProductID", "product_id", ""),
	"variant_id":        metadata.NullableStringField("VariantID", "variant_id"),
	"title":             metadata.StringField("Title", "title", ""),
	"sku":               metadata.NullableStringField("Sku", "sku"),
	"price_cents":       metadata.BigIntField("PriceCents", "price_cents", false),
	"quantity":          metadata.BigIntField("Quantity", "quantity", false),
	"requires_shipping": metadata.BoolField("RequiresShipping", "requires_shipping", "true"),
	"taxable":           metadata.BoolField("Taxable", "taxable", "true"),
	"line_total_cents":  metadata.BigIntField("LineTotalCents", "line_total_cents", false),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"inventory_item_id": metadata.NullableStringField("InventoryItemID", "inventory_item_id"),
	"metadata":          metadata.JSONField("Metadata", "metadata"),
})
