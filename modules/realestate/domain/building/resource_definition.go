package building

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "buildings"

var ResourceDefinition = metadata.BaseResource("Building", TableName, map[string]metadata.FieldDefinition{
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":     metadata.LegacyTenantField(false),
	"project_id":    metadata.StringField("ProjectID", "project_id", ""),
	"code":          metadata.StringField("Code", "code", ""),
	"name":          metadata.StringField("Name", "name", ""),
	"building_type": metadata.StringField("BuildingType", "building_type", ""),
	"floor_count":   metadata.IntField("FloorCount", "floor_count", "0"),
	"unit_count":    metadata.IntField("UnitCount", "unit_count", "0"),
	"status":        metadata.StringField("Status", "status", ""),
})
