package inventoryreservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "inventory_reservations"

var ResourceDefinition = metadata.BaseResource("InventoryReservation", TableName, map[string]metadata.FieldDefinition{
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":         metadata.LegacyTenantField(false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"location_id":       metadata.StringField("LocationID", "location_id", ""),
	"inventory_item_id": metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"channel_id":        metadata.StringField("ChannelID", "channel_id", ""),
	"quantity":          metadata.BigIntField("Quantity", "quantity", false),
	"status":            metadata.EnumField("Status", "status", []string{"active", "committed", "released", "expired", "canceled"}),
	"owner_type":        metadata.EnumField("OwnerType", "owner_type", []string{"cart", "checkout", "order", "pos_sale", "marketplace_order", "manual"}),
	"owner_id":          metadata.StringField("OwnerID", "owner_id", ""),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"payload_hash":      metadata.StringField("PayloadHash", "payload_hash", ""),
	"expires_at":        metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"released_at":       metadata.NullableTimeField("ReleasedAt", "released_at"),
	"release_reason":    metadata.NullableStringField("ReleaseReason", "release_reason"),
})
