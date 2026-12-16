package harvestinventorylot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "harvest_inventory_lots"

var ResourceDefinition = metadata.BaseResource("HarvestInventoryLot", TableName, map[string]metadata.FieldDefinition{
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":          metadata.LegacyTenantField(false),
	"farm_id":            metadata.StringField("FarmID", "farm_id", ""),
	"field_id":           metadata.NullableStringField("FieldID", "field_id"),
	"crop_plan_id":       metadata.NullableStringField("CropPlanID", "crop_plan_id"),
	"crop_type":          metadata.StringField("CropType", "crop_type", ""),
	"harvested_quantity": metadata.FloatField("HarvestedQuantity", "harvested_quantity", false),
	"reserved_quantity":  metadata.FloatField("ReservedQuantity", "reserved_quantity", false),
	"sold_quantity":      metadata.FloatField("SoldQuantity", "sold_quantity", false),
	"discarded_quantity": metadata.FloatField("DiscardedQuantity", "discarded_quantity", false),
	"available_quantity": metadata.FloatField("AvailableQuantity", "available_quantity", false),
	"unit":               metadata.StringField("Unit", "unit", ""),
	"status":             metadata.StringField("Status", "status", ""),
	"quality":            metadata.NullableStringField("Quality", "quality"),
	"notes":              metadata.TextField("Notes", "notes"),
})
