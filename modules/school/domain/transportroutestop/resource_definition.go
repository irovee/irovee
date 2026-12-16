package transportroutestop

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transport_route_stops"

var ResourceDefinition = metadata.BaseResource("TransportRouteStop", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"dwell_seconds":          metadata.IntField("DwellSeconds", "dwell_seconds", "0"),
	"route_id":               metadata.UUIDField("RouteID", "route_id", false),
	"scheduled_dropoff_time": metadata.NullableTimeField("ScheduledDropoffTime", "scheduled_dropoff_time"),
	"scheduled_pickup_time":  metadata.NullableTimeField("ScheduledPickupTime", "scheduled_pickup_time"),
	"sequence":               metadata.IntField("Sequence", "sequence", ""),
	"status":                 metadata.EnumField("Status", "status", []string{"ACTIVE", "SKIPPED", "INACTIVE"}),
	"stop_id":                metadata.UUIDField("StopID", "stop_id", false),
	"version":                metadata.BigIntField("Version", "version", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
