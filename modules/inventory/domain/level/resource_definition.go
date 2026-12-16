package level

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "levels"

var ResourceDefinition = metadata.BaseResource("Level", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"available":         metadata.BigIntField("Available", "available", false),
	"committed":         metadata.BigIntField("Committed", "committed", false),
	"incoming":          metadata.BigIntField("Incoming", "incoming", false),
	"inventory_item_id": metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"location_id":       metadata.StringField("LocationID", "location_id", ""),
	"reserved":          metadata.BigIntField("Reserved", "reserved", false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
})
