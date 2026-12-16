package transportstop

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transport_stops"

var ResourceDefinition = metadata.BaseResource("TransportStop", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"address_id":             metadata.UUIDField("AddressID", "address_id", true),
	"code":                   metadata.StringField("Code", "code", ""),
	"geofence_radius_meters": metadata.IntField("GeofenceRadiusMeters", "geofence_radius_meters", "100"),
	"latitude":               metadata.NumericField("Latitude", "latitude", false),
	"longitude":              metadata.NumericField("Longitude", "longitude", false),
	"name":                   metadata.StringField("Name", "name", ""),
	"school_id":              metadata.UUIDField("SchoolID", "school_id", false),
	"status":                 metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":                metadata.BigIntField("Version", "version", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
