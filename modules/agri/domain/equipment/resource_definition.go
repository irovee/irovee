package equipment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "equipment"

var ResourceDefinition = metadata.BaseResource("Equipment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"equipment_type": metadata.StringField("EquipmentType", "equipment_type", ""),
	"farm_id":        metadata.NullableStringField("FarmID", "farm_id"),
	"name":           metadata.StringField("Name", "name", ""),
	"status":         metadata.EnumField("Status", "status", []string{"active", "maintenance", "inactive", "archived"}),
	"created_by":     metadata.TextField("CreatedBy", "created_by"),
	"updated_by":     metadata.TextField("UpdatedBy", "updated_by"),
})
