package triptrackingsession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trip_tracking_sessions"

var ResourceDefinition = metadata.BaseResource("TripTrackingSession", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"driver_staff_id":  metadata.UUIDField("DriverStaffID", "driver_staff_id", false),
	"ended_at":         metadata.NullableTimeField("EndedAt", "ended_at"),
	"gps_device_id":    metadata.UUIDField("GpsDeviceID", "gps_device_id", false),
	"last_position_at": metadata.NullableTimeField("LastPositionAt", "last_position_at"),
	"started_at":       metadata.TimeField("StartedAt", "started_at"),
	"status":           metadata.EnumField("Status", "status", []string{"ACTIVE", "STALE", "ENDED", "REVOKED"}),
	"trip_id":          metadata.UUIDField("TripID", "trip_id", false),
	"version":          metadata.BigIntField("Version", "version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
