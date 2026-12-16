package tripexception

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trip_exceptions"

var ResourceDefinition = metadata.BaseResource("TripException", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"details_json":   metadata.JSONField("DetailsJson", "details_json"),
	"event_at":       metadata.TimeField("EventAt", "event_at"),
	"exception_type": metadata.EnumField("ExceptionType", "exception_type", []string{"LATE", "MISSED_STOP", "NO_SHOW", "ROUTE_DEVIATION", "DEVICE_OFFLINE", "SAFETY"}),
	"resolved_at":    metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"resolved_by":    metadata.UUIDField("ResolvedBy", "resolved_by", true),
	"route_stop_id":  metadata.UUIDField("RouteStopID", "route_stop_id", true),
	"status":         metadata.EnumField("Status", "status", []string{"OPEN", "ACKNOWLEDGED", "RESOLVED", "DISMISSED"}),
	"trip_id":        metadata.UUIDField("TripID", "trip_id", false),
	"trip_rider_id":  metadata.UUIDField("TripRiderID", "trip_rider_id", true),
	"version":        metadata.BigIntField("Version", "version", false),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
