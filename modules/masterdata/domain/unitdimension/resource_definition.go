package unitdimension

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "unit_dimensions"

var ResourceDefinition = metadata.BaseResource("UnitDimension", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"dimension_code": metadata.StringField("DimensionCode", "dimension_code", ""),
	"name":           metadata.StringField("Name", "name", ""),
	"base_unit_id":   metadata.UUIDField("BaseUnitID", "base_unit_id", true),
	"status":         metadata.StringField("Status", "status", ""),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
})
