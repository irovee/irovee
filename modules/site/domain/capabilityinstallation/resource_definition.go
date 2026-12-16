package capabilityinstallation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "capability_installations"

var ResourceDefinition = metadata.BaseResource("CapabilityInstallation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"capability_key":     metadata.StringField("CapabilityKey", "capability_key", ""),
	"capability_version": metadata.StringField("CapabilityVersion", "capability_version", ""),
	"configuration":      metadata.JSONField("Configuration", "configuration"),
	"exportable":         metadata.BoolField("Exportable", "exportable", "false"),
	"route_prefix":       metadata.NullableStringField("RoutePrefix", "route_prefix"),
	"site_id":            metadata.StringField("SiteID", "site_id", ""),
	"status":             metadata.EnumField("Status", "status", []string{"enabled", "disabled"}),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
