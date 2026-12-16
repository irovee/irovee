package unitconversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "unit_conversions"

var ResourceDefinition = metadata.BaseResource("UnitConversion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"from_unit_id":      metadata.UUIDField("FromUnitID", "from_unit_id", false),
	"to_unit_id":        metadata.UUIDField("ToUnitID", "to_unit_id", false),
	"multiplier":        metadata.NumericField("Multiplier", "multiplier", false),
	"conversion_offset": metadata.NumericField("ConversionOffset", "conversion_offset", false),
	"precision_scale":   metadata.IntField("PrecisionScale", "precision_scale", ""),
	"effective_from":    metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":      metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
})
