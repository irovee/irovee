package transportriderassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transport_rider_assignments"

var ResourceDefinition = metadata.BaseResource("TransportRiderAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"default_vehicle_id":    metadata.UUIDField("DefaultVehicleID", "default_vehicle_id", true),
	"drop_route_stop_id":    metadata.UUIDField("DropRouteStopID", "drop_route_stop_id", true),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"notes":                 metadata.TextField("Notes", "notes"),
	"pickup_route_stop_id":  metadata.UUIDField("PickupRouteStopID", "pickup_route_stop_id", true),
	"rider_type":            metadata.EnumField("RiderType", "rider_type", []string{"STUDENT", "STAFF"}),
	"route_id":              metadata.UUIDField("RouteID", "route_id", false),
	"school_id":             metadata.UUIDField("SchoolID", "school_id", false),
	"staff_profile_id":      metadata.UUIDField("StaffProfileID", "staff_profile_id", true),
	"status":                metadata.EnumField("Status", "status", []string{"ACTIVE", "SUSPENDED", "ENDED"}),
	"student_enrollment_id": metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", true),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
