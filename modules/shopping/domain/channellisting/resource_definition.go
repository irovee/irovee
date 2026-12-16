package channellisting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "channel_listings"

var ResourceDefinition = metadata.BaseResource("ChannelListing", TableName, map[string]metadata.FieldDefinition{
	"created_by":          metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":          metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":           metadata.LegacyTenantField(false),
	"store_id":            metadata.StringField("StoreID", "store_id", ""),
	"channel_id":          metadata.StringField("ChannelID", "channel_id", ""),
	"product_id":          metadata.StringField("ProductID", "product_id", ""),
	"product_variant_id":  metadata.StringField("ProductVariantID", "product_variant_id", ""),
	"inventory_item_id":   metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"external_listing_id": metadata.StringField("ExternalListingID", "external_listing_id", ""),
	"external_sku":        metadata.StringField("ExternalSku", "external_sku", ""),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "published", "inactive", "blocked", "error", "archived"}),
	"currency_code":       metadata.StringField("CurrencyCode", "currency_code", ""),
	"price_cents":         metadata.BigIntField("PriceCents", "price_cents", false),
	"metadata":            metadata.JSONField("Metadata", "metadata"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
