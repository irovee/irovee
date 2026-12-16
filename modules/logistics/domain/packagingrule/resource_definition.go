package packagingrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "packaging_rules"

var ResourceDefinition = metadata.BaseResource("PackagingRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"inventory_item_ref": metadata.UUIDField("InventoryItemRef", "inventory_item_ref", false),
	"length_mm":          metadata.BigIntField("LengthMm", "length_mm", false),
	"width_mm":           metadata.BigIntField("WidthMm", "width_mm", false),
	"height_mm":          metadata.BigIntField("HeightMm", "height_mm", false),
	"unit_weight_grams":  metadata.BigIntField("UnitWeightGrams", "unit_weight_grams", false),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"version":            metadata.BigIntField("Version", "version", false),
})
