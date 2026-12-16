package extensioninstallation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extension_installations"

var ResourceDefinition = metadata.BaseResource("ExtensionInstallation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"configuration":         metadata.JSONField("Configuration", "configuration"),
	"consented_hosts":       metadata.JSONField("ConsentedHosts", "consented_hosts"),
	"consented_permissions": metadata.JSONField("ConsentedPermissions", "consented_permissions"),
	"installed_at":          metadata.NullableTimeField("InstalledAt", "installed_at"),
	"last_error":            metadata.TextField("LastError", "last_error"),
	"listing_id":            metadata.StringField("ListingID", "listing_id", ""),
	"previous_release_id":   metadata.NullableStringField("PreviousReleaseID", "previous_release_id"),
	"purge_after":           metadata.NullableTimeField("PurgeAfter", "purge_after"),
	"release_id":            metadata.StringField("ReleaseID", "release_id", ""),
	"site_id":               metadata.NullableStringField("SiteID", "site_id"),
	"status":                metadata.EnumField("Status", "status", []string{"installing", "enabled", "disabled", "upgrading", "uninstalling", "uninstalled", "failed", "purge_scheduled", "purged"}),
	"target_scope":          metadata.EnumField("TargetScope", "target_scope", []string{"app", "site"}),
	"uninstalled_at":        metadata.NullableTimeField("UninstalledAt", "uninstalled_at"),
	"update_policy":         metadata.EnumField("UpdatePolicy", "update_policy", []string{"manual", "auto_patch", "auto_compatible"}),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
})
