package adjustment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "adjustments"

var ResourceDefinition = metadata.BaseResource("Adjustment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"delta":             metadata.BigIntField("Delta", "delta", false),
	"inventory_item_id": metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"location_id":       metadata.StringField("LocationID", "location_id", ""),
	"note":              metadata.TextField("Note", "note"),
	"reason":            metadata.StringField("Reason", "reason", ""),
	"reference_id":      metadata.NullableStringField("ReferenceID", "reference_id"),
	"reference_type":    metadata.NullableStringField("ReferenceType", "reference_type"),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
})
