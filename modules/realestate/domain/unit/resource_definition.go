package unit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "units"

var ResourceDefinition = metadata.BaseResource("Unit", TableName, map[string]metadata.FieldDefinition{
	"created_by":               metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":               metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":                metadata.LegacyTenantField(false),
	"project_id":               metadata.StringField("ProjectID", "project_id", ""),
	"building_id":              metadata.StringField("BuildingID", "building_id", ""),
	"floor_id":                 metadata.StringField("FloorID", "floor_id", ""),
	"unit_no":                  metadata.StringField("UnitNo", "unit_no", ""),
	"unit_type":                metadata.StringField("UnitType", "unit_type", ""),
	"bhk_type":                 metadata.NullableStringField("BhkType", "bhk_type"),
	"carpet_area_sqft":         metadata.IntField("CarpetAreaSqft", "carpet_area_sqft", "0"),
	"builtup_area_sqft":        metadata.IntField("BuiltupAreaSqft", "builtup_area_sqft", "0"),
	"super_builtup_area_sqft":  metadata.IntField("SuperBuiltupAreaSqft", "super_builtup_area_sqft", "0"),
	"base_price_cents":         metadata.BigIntField("BasePriceCents", "base_price_cents", false),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"facing":                   metadata.NullableStringField("Facing", "facing"),
	"status":                   metadata.StringField("Status", "status", ""),
	"reservation_amount_cents": metadata.BigIntField("ReservationAmountCents", "reservation_amount_cents", false),
})
