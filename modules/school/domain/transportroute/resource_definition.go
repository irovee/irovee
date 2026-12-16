package transportroute

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transport_routes"

var ResourceDefinition = metadata.BaseResource("TransportRoute", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"campus_id":  metadata.UUIDField("CampusID", "campus_id", true),
	"code":       metadata.StringField("Code", "code", ""),
	"name":       metadata.StringField("Name", "name", ""),
	"route_type": metadata.EnumField("RouteType", "route_type", []string{"PICKUP", "DROPOFF", "BIDIRECTIONAL"}),
	"school_id":  metadata.UUIDField("SchoolID", "school_id", false),
	"status":     metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":    metadata.BigIntField("Version", "version", false),
	"created_by": metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by": metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
