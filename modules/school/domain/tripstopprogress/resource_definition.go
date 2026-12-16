package tripstopprogress

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trip_stop_progress"

var ResourceDefinition = metadata.BaseResource("TripStopProgress", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"arrived_at":    metadata.NullableTimeField("ArrivedAt", "arrived_at"),
	"departed_at":   metadata.NullableTimeField("DepartedAt", "departed_at"),
	"position_id":   metadata.UUIDField("PositionID", "position_id", true),
	"route_stop_id": metadata.UUIDField("RouteStopID", "route_stop_id", false),
	"status":        metadata.EnumField("Status", "status", []string{"PENDING", "APPROACHING", "ARRIVED", "DEPARTED", "SKIPPED"}),
	"trip_id":       metadata.UUIDField("TripID", "trip_id", false),
	"version":       metadata.BigIntField("Version", "version", false),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
