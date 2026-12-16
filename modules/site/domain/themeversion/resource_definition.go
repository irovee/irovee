package themeversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "theme_versions"

var ResourceDefinition = metadata.BaseResource("ThemeVersion", TableName, map[string]metadata.FieldDefinition{
	"compatible_modules": metadata.JSONField("CompatibleModules", "compatible_modules"),
	"default_tokens":     metadata.JSONField("DefaultTokens", "default_tokens"),
	// legacy: carried-over owner_tenant_id (descriptor/reference, not a scope discriminator).
	"owner_tenant_id":   metadata.LegacyCarried(metadata.NullableStringField("OwnerTenantID", "owner_tenant_id")),
	"package_ref":       metadata.StringField("PackageRef", "package_ref", ""),
	"preview_assets":    metadata.JSONField("PreviewAssets", "preview_assets"),
	"published_at":      metadata.NullableTimeField("PublishedAt", "published_at"),
	"runtime_version":   metadata.StringField("RuntimeVersion", "runtime_version", ""),
	"section_templates": metadata.JSONField("SectionTemplates", "section_templates"),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "published", "archived"}),
	"theme_id":          metadata.StringField("ThemeID", "theme_id", ""),
	"token_schema":      metadata.JSONField("TokenSchema", "token_schema"),
	"version_label":     metadata.StringField("VersionLabel", "version_label", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"package_manifest":  metadata.JSONField("PackageManifest", "package_manifest"),
	"preview_fixture":   metadata.JSONField("PreviewFixture", "preview_fixture"),
	"preview_available": metadata.BoolField("PreviewAvailable", "preview_available", "false"),
	"supported_routes":  metadata.JSONField("SupportedRoutes", "supported_routes"),
})
