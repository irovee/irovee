package inventoryadjustment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "inventory_adjustments"

var ResourceDefinition = metadata.BaseResource("InventoryAdjustment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"inventory_item_id": metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"location_id":       metadata.StringField("LocationID", "location_id", ""),
	"delta":             metadata.BigIntField("Delta", "delta", false),
	"reason":            metadata.StringField("Reason", "reason", ""),
	"reference_type":    metadata.NullableStringField("ReferenceType", "reference_type"),
	"reference_id":      metadata.NullableStringField("ReferenceID", "reference_id"),
	"note":              metadata.TextField("Note", "note"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
})
