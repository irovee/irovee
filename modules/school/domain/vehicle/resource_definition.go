package vehicle

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "vehicles"

var ResourceDefinition = metadata.BaseResource("Vehicle", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"capacity":            metadata.IntField("Capacity", "capacity", ""),
	"code":                metadata.StringField("Code", "code", ""),
	"gps_device_id":       metadata.UUIDField("GpsDeviceID", "gps_device_id", true),
	"registration_number": metadata.StringField("RegistrationNumber", "registration_number", ""),
	"school_id":           metadata.UUIDField("SchoolID", "school_id", false),
	"status":              metadata.EnumField("Status", "status", []string{"ACTIVE", "MAINTENANCE", "INACTIVE"}),
	"vehicle_type_id":     metadata.UUIDField("VehicleTypeID", "vehicle_type_id", true),
	"version":             metadata.BigIntField("Version", "version", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
