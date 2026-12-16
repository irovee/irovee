package reservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reservations"

var ResourceDefinition = metadata.BaseResource("Reservation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"channel_id":        metadata.StringField("ChannelID", "channel_id", ""),
	"expires_at":        metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"inventory_item_id": metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"location_id":       metadata.StringField("LocationID", "location_id", ""),
	"owner_id":          metadata.StringField("OwnerID", "owner_id", ""),
	"owner_type":        metadata.StringField("OwnerType", "owner_type", ""),
	"payload_hash":      metadata.StringField("PayloadHash", "payload_hash", ""),
	"quantity":          metadata.BigIntField("Quantity", "quantity", false),
	"release_reason":    metadata.NullableStringField("ReleaseReason", "release_reason"),
	"released_at":       metadata.NullableTimeField("ReleasedAt", "released_at"),
	"status":            metadata.StringField("Status", "status", ""),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
})
