package farm

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "farms"

var ResourceDefinition = metadata.BaseResource("Farm", TableName, map[string]metadata.FieldDefinition{
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":  metadata.LegacyTenantField(false),
	"name":       metadata.StringField("Name", "name", ""),
	"location":   metadata.NullableStringField("Location", "location"),
	"soil_type":  metadata.NullableStringField("SoilType", "soil_type"),
	"size_acres": metadata.FloatField("SizeAcres", "size_acres", false),
	"status":     metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
})
