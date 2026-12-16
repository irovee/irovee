package listing

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "listings"

var ResourceDefinition = metadata.BaseResource("Listing", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"currency_code":             metadata.StringField("CurrencyCode", "currency_code", ""),
	"description":               metadata.TextField("Description", "description"),
	"farm_id":                   metadata.StringField("FarmID", "farm_id", ""),
	"field_id":                  metadata.NullableStringField("FieldID", "field_id"),
	"inventory_lot_id":          metadata.NullableStringField("InventoryLotID", "inventory_lot_id"),
	"last_callback_event_id":    metadata.NullableStringField("LastCallbackEventID", "last_callback_event_id"),
	"listing_type":              metadata.EnumField("ListingType", "listing_type", []string{"land", "produce", "livestock"}),
	"livestock_id":              metadata.NullableStringField("LivestockID", "livestock_id"),
	"ownership_expires_at":      metadata.NullableTimeField("OwnershipExpiresAt", "ownership_expires_at"),
	"ownership_status":          metadata.NullableStringField("OwnershipStatus", "ownership_status"),
	"ownership_verification_id": metadata.NullableStringField("OwnershipVerificationID", "ownership_verification_id"),
	"price_amount":              metadata.FloatField("PriceAmount", "price_amount", false),
	"quantity":                  metadata.FloatField("Quantity", "quantity", false),
	"shopping_listing_id":       metadata.NullableStringField("ShoppingListingID", "shopping_listing_id"),
	"shopping_order_id":         metadata.NullableStringField("ShoppingOrderID", "shopping_order_id"),
	"shopping_sync_status":      metadata.StringField("ShoppingSyncStatus", "shopping_sync_status", ""),
	"shopping_synced_at":        metadata.NullableTimeField("ShoppingSyncedAt", "shopping_synced_at"),
	"status":                    metadata.EnumField("Status", "status", []string{"draft", "reserved", "published", "sold", "cancelled", "archived"}),
	"title":                     metadata.StringField("Title", "title", ""),
	"unit":                      metadata.StringField("Unit", "unit", ""),
	"created_by":                metadata.TextField("CreatedBy", "created_by"),
	"updated_by":                metadata.TextField("UpdatedBy", "updated_by"),
})
