package unitsofmeasure

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "units_of_measure"

var ResourceDefinition = metadata.BaseResource("UnitsOfMeasure", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"unit_code":      metadata.StringField("UnitCode", "unit_code", ""),
	"name":           metadata.StringField("Name", "name", ""),
	"symbol":         metadata.StringField("Symbol", "symbol", ""),
	"dimension_id":   metadata.UUIDField("DimensionID", "dimension_id", false),
	"scale":          metadata.IntField("Scale", "scale", "6"),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":         metadata.StringField("Status", "status", ""),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
})
