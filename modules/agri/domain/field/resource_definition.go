package field

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fields"

var ResourceDefinition = metadata.BaseResource("Field", TableName, map[string]metadata.FieldDefinition{
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":       metadata.LegacyTenantField(false),
	"farm_id":         metadata.StringField("FarmID", "farm_id", ""),
	"name":            metadata.StringField("Name", "name", ""),
	"area_acres":      metadata.FloatField("AreaAcres", "area_acres", false),
	"crop_type":       metadata.NullableStringField("CropType", "crop_type"),
	"irrigation_type": metadata.NullableStringField("IrrigationType", "irrigation_type"),
	"soil_health":     metadata.NullableStringField("SoilHealth", "soil_health"),
	"status":          metadata.EnumField("Status", "status", []string{"active", "fallow", "inactive", "archived"}),
})
