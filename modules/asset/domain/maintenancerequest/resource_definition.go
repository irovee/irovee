package maintenancerequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "maintenance_requests"

var ResourceDefinition = metadata.BaseResource("MaintenanceRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"version_no":   metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"asset_id":     metadata.UUIDField("AssetID", "asset_id", false),
	"request_code": metadata.StringField("RequestCode", "request_code", ""),
	"request_type": metadata.EnumField("RequestType", "request_type", []string{"preventive", "corrective", "inspection"}),
	"priority":     metadata.EnumField("Priority", "priority", []string{"low", "normal", "high", "critical"}),
	"requested_at": metadata.TimeField("RequestedAt", "requested_at"),
	"status":       metadata.EnumField("Status", "status", []string{"open", "accepted", "completed", "cancelled"}),
})
