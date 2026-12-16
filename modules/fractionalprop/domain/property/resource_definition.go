package property

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "properties"

var ResourceDefinition = metadata.BaseResource("Property", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"address":           metadata.NullableStringField("Address", "address"),
	"area_sqft":         metadata.BigIntField("AreaSqft", "area_sqft", false),
	"bathrooms":         metadata.BigIntField("Bathrooms", "bathrooms", false),
	"bedrooms":          metadata.BigIntField("Bedrooms", "bedrooms", false),
	"city":              metadata.NullableStringField("City", "city"),
	"code":              metadata.StringField("Code", "code", ""),
	"country":           metadata.NullableStringField("Country", "country"),
	"maintenance_cents": metadata.BigIntField("MaintenanceCents", "maintenance_cents", false),
	"name":              metadata.StringField("Name", "name", ""),
	"occupancy_status":  metadata.EnumField("OccupancyStatus", "occupancy_status", []string{"vacant", "occupied", "booked", "under_maintenance", "unavailable"}),
	"ownership_status":  metadata.EnumField("OwnershipStatus", "ownership_status", []string{"open", "partially_allocated", "fully_allocated", "blocked", "closed"}),
	"postal_code":       metadata.NullableStringField("PostalCode", "postal_code"),
	"property_type":     metadata.EnumField("PropertyType", "property_type", []string{"flat", "apartment", "villa", "plot", "land", "farm_land", "commercial_unit", "other"}),
	"share_price_cents": metadata.BigIntField("SharePriceCents", "share_price_cents", false),
	"state":             metadata.NullableStringField("State", "state"),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "active", "suspended", "archived"}),
	"total_shares":      metadata.BigIntField("TotalShares", "total_shares", false),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
})
