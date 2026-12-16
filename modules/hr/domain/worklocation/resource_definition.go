package worklocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "work_locations"

var ResourceDefinition = metadata.BaseResource("WorkLocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"address_id":             metadata.UUIDField("AddressID", "address_id", true),
	"city_id":                metadata.UUIDField("CityID", "city_id", true),
	"code":                   metadata.StringField("Code", "code", ""),
	"country_code":           metadata.StringField("CountryCode", "country_code", ""),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"establishment_id":       metadata.UUIDField("EstablishmentID", "establishment_id", true),
	"geofence_radius_meters": metadata.NullableIntField("GeofenceRadiusMeters", "geofence_radius_meters"),
	"holiday_calendar_id":    metadata.UUIDField("HolidayCalendarID", "holiday_calendar_id", true),
	"latitude":               metadata.NumericField("Latitude", "latitude", true),
	"legal_entity_id":        metadata.UUIDField("LegalEntityID", "legal_entity_id", false),
	"location_type_id":       metadata.UUIDField("LocationTypeID", "location_type_id", false),
	"longitude":              metadata.NumericField("Longitude", "longitude", true),
	"name":                   metadata.StringField("Name", "name", ""),
	"state_province_id":      metadata.UUIDField("StateProvinceID", "state_province_id", true),
	"status":                 metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"timezone":               metadata.StringField("Timezone", "timezone", ""),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
