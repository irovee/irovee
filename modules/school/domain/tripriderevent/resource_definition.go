package tripriderevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trip_rider_events"

var ResourceDefinition = metadata.BaseResource("TripRiderEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"action":          metadata.EnumField("Action", "action", []string{"PICKED_UP", "DROPPED", "SKIPPED", "RETURNED_TO_SCHOOL", "EXCEPTION"}),
	"actor_id":        metadata.UUIDField("ActorID", "actor_id", false),
	"event_at":        metadata.TimeField("EventAt", "event_at"),
	"gps_position_id": metadata.UUIDField("GpsPositionID", "gps_position_id", true),
	"notes":           metadata.TextField("Notes", "notes"),
	"route_stop_id":   metadata.UUIDField("RouteStopID", "route_stop_id", true),
	"school_id":       metadata.UUIDField("SchoolID", "school_id", false),
	"trip_id":         metadata.UUIDField("TripID", "trip_id", false),
	"trip_rider_id":   metadata.UUIDField("TripRiderID", "trip_rider_id", false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
