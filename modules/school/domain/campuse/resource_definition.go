package campuse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "campuses"

var ResourceDefinition = metadata.BaseResource("Campuse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"address_id":             metadata.UUIDField("AddressID", "address_id", true),
	"code":                   metadata.StringField("Code", "code", ""),
	"contact_email":          metadata.NullableStringField("ContactEmail", "contact_email"),
	"contact_phone":          metadata.NullableStringField("ContactPhone", "contact_phone"),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"geofence_radius_meters": metadata.NullableIntField("GeofenceRadiusMeters", "geofence_radius_meters"),
	"is_main":                metadata.BoolField("IsMain", "is_main", "false"),
	"latitude":               metadata.NumericField("Latitude", "latitude", true),
	"longitude":              metadata.NumericField("Longitude", "longitude", true),
	"name":                   metadata.StringField("Name", "name", ""),
	"principal_staff_id":     metadata.UUIDField("PrincipalStaffID", "principal_staff_id", true),
	"school_id":              metadata.UUIDField("SchoolID", "school_id", false),
	"short_name":             metadata.NullableStringField("ShortName", "short_name"),
	"status":                 metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "CLOSED"}),
	"timezone":               metadata.StringField("Timezone", "timezone", ""),
	"version":                metadata.BigIntField("Version", "version", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
