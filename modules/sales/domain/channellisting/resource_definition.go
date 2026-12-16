package channellisting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "channel_listings"

var ResourceDefinition = metadata.BaseResource("ChannelListing", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"channel_id":          metadata.StringField("ChannelID", "channel_id", ""),
	"currency_code":       metadata.StringField("CurrencyCode", "currency_code", ""),
	"external_listing_id": metadata.StringField("ExternalListingID", "external_listing_id", ""),
	"external_sku":        metadata.StringField("ExternalSku", "external_sku", ""),
	"inventory_item_id":   metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"metadata":            metadata.JSONField("Metadata", "metadata"),
	"price_cents":         metadata.BigIntField("PriceCents", "price_cents", false),
	"product_id":          metadata.StringField("ProductID", "product_id", ""),
	"product_variant_id":  metadata.StringField("ProductVariantID", "product_variant_id", ""),
	"status":              metadata.StringField("Status", "status", ""),
	"store_id":            metadata.StringField("StoreID", "store_id", ""),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
