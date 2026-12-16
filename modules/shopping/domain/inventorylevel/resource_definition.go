package inventorylevel

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "inventory_levels"

var ResourceDefinition = metadata.BaseResource("InventoryLevel", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"inventory_item_id": metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"location_id":       metadata.StringField("LocationID", "location_id", ""),
	"available":         metadata.BigIntField("Available", "available", false),
	"committed":         metadata.BigIntField("Committed", "committed", false),
	"incoming":          metadata.BigIntField("Incoming", "incoming", false),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"reserved":          metadata.BigIntField("Reserved", "reserved", false),
})
