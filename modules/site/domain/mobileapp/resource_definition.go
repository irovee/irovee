package mobileapp

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mobile_apps"

var ResourceDefinition = metadata.BaseResource("MobileApp", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"android_package": metadata.NullableStringField("AndroidPackage", "android_package"),
	"app_key":         metadata.StringField("AppKey", "app_key", ""),
	"app_model":       metadata.EnumField("AppModel", "app_model", []string{"shared", "white_label"}),
	"branding":        metadata.JSONField("Branding", "branding"),
	"bundle_id":       metadata.NullableStringField("BundleID", "bundle_id"),
	"display_name":    metadata.StringField("DisplayName", "display_name", ""),
	"enabled_targets": metadata.JSONField("EnabledTargets", "enabled_targets"),
	"site_id":         metadata.StringField("SiteID", "site_id", ""),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "active", "archived"}),
	// legacy: carried-over tenant_resolution (descriptor/reference, not a scope discriminator).
	"tenant_resolution": metadata.LegacyCarried(metadata.EnumField("TenantResolution", "tenant_resolution", []string{"login", "domain", "pinned"})),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"project_id":        metadata.UUIDField("ProjectID", "project_id", true),
})
