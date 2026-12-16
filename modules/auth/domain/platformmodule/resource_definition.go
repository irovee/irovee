package platformmodule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "platform_modules"

var ResourceDefinition = metadata.BaseResource("PlatformModule", TableName, map[string]metadata.FieldDefinition{
	"module_key":       metadata.TextField("ModuleKey", "module_key"),
	"display_name":     metadata.TextField("DisplayName", "display_name"),
	"description":      metadata.TextField("Description", "description"),
	"manifest_version": metadata.TextField("ManifestVersion", "manifest_version"),
	"status":           metadata.TextField("Status", "status"),
	"origin":           metadata.EnumField("Origin", "origin", []string{"platform"}),
	"owner_app_id":     metadata.UUIDField("OwnerAppID", "owner_app_id", true),
	"purge_mode":       metadata.TextField("PurgeMode", "purge_mode"),
	"purge_readiness":  metadata.TextField("PurgeReadiness", "purge_readiness"),
	"removable":        metadata.BoolField("Removable", "removable", "true"),
	"archived_at":      metadata.NullableTimeField("ArchivedAt", "archived_at"),
})
