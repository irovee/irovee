package triprider

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trip_riders"

var ResourceDefinition = metadata.BaseResource("TripRider", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"boarding_status":       metadata.EnumField("BoardingStatus", "boarding_status", []string{"PENDING", "BOARDED", "MISSED", "CANCELLED"}),
	"dropoff_status":        metadata.EnumField("DropoffStatus", "dropoff_status", []string{"PENDING", "DROPPED", "RETAINED", "RETURNED_TO_SCHOOL", "CANCELLED"}),
	"dropped_at":            metadata.NullableTimeField("DroppedAt", "dropped_at"),
	"guardian_id":           metadata.UUIDField("GuardianID", "guardian_id", true),
	"picked_up_at":          metadata.NullableTimeField("PickedUpAt", "picked_up_at"),
	"rider_type":            metadata.EnumField("RiderType", "rider_type", []string{"STUDENT", "STAFF"}),
	"route_stop_id":         metadata.UUIDField("RouteStopID", "route_stop_id", false),
	"school_id":             metadata.UUIDField("SchoolID", "school_id", false),
	"staff_profile_id":      metadata.UUIDField("StaffProfileID", "staff_profile_id", true),
	"student_enrollment_id": metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", true),
	"trip_id":               metadata.UUIDField("TripID", "trip_id", false),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
