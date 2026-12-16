package transporttrip

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transport_trips"

var ResourceDefinition = metadata.BaseResource("TransportTrip", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"direction":       metadata.EnumField("Direction", "direction", []string{"PICKUP", "DROPOFF"}),
	"driver_staff_id": metadata.UUIDField("DriverStaffID", "driver_staff_id", false),
	"ended_at":        metadata.NullableTimeField("EndedAt", "ended_at"),
	"route_id":        metadata.UUIDField("RouteID", "route_id", false),
	"school_id":       metadata.UUIDField("SchoolID", "school_id", false),
	"started_at":      metadata.NullableTimeField("StartedAt", "started_at"),
	"status":          metadata.EnumField("Status", "status", []string{"PLANNED", "BOARDING", "IN_PROGRESS", "COMPLETED", "CANCELLED"}),
	"trip_date":       metadata.TimeField("TripDate", "trip_date"),
	"vehicle_id":      metadata.UUIDField("VehicleID", "vehicle_id", false),
	"version":         metadata.BigIntField("Version", "version", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
