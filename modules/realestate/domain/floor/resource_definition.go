package floor

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "floors"

var ResourceDefinition = metadata.BaseResource("Floor", TableName, map[string]metadata.FieldDefinition{
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":   metadata.LegacyTenantField(false),
	"project_id":  metadata.StringField("ProjectID", "project_id", ""),
	"building_id": metadata.StringField("BuildingID", "building_id", ""),
	"code":        metadata.StringField("Code", "code", ""),
	"name":        metadata.StringField("Name", "name", ""),
	"level_no":    metadata.IntField("LevelNo", "level_no", "0"),
	"unit_count":  metadata.IntField("UnitCount", "unit_count", "0"),
	"status":      metadata.StringField("Status", "status", ""),
})
