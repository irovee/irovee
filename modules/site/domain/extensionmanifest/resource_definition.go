package extensionmanifest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "extension_manifests"

var ResourceDefinition = metadata.BaseResource("ExtensionManifest", TableName, map[string]metadata.FieldDefinition{
	"block_definitions":      metadata.JSONField("BlockDefinitions", "block_definitions"),
	"compatible_theme_slots": metadata.JSONField("CompatibleThemeSlots", "compatible_theme_slots"),
	"config_schemas":         metadata.JSONField("ConfigSchemas", "config_schemas"),
	"data_resolvers":         metadata.JSONField("DataResolvers", "data_resolvers"),
	"manifest_key":           metadata.StringField("ManifestKey", "manifest_key", ""),
	"manifest_version":       metadata.StringField("ManifestVersion", "manifest_version", ""),
	"module_key":             metadata.StringField("ModuleKey", "module_key", ""),
	"permissions":            metadata.JSONField("Permissions", "permissions"),
	"provider_key":           metadata.StringField("ProviderKey", "provider_key", ""),
	"renderer_contracts":     metadata.JSONField("RendererContracts", "renderer_contracts"),
	"review_status":          metadata.EnumField("ReviewStatus", "review_status", []string{"draft", "review", "approved", "rejected", "suspended"}),
	"runtime_version":        metadata.StringField("RuntimeVersion", "runtime_version", ""),
	"security_declarations":  metadata.JSONField("SecurityDeclarations", "security_declarations"),
	"vendor_id":              metadata.NullableStringField("VendorID", "vendor_id"),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":             metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":             metadata.NullableStringField("UpdatedBy", "updated_by"),
	"capability_manifest":    metadata.JSONField("CapabilityManifest", "capability_manifest"),
	"manifest_checksum":      metadata.StringField("ManifestChecksum", "manifest_checksum", ""),
	"provenance":             metadata.EnumField("Provenance", "provenance", []string{"module_submission", "platform_builtin", "manual_import"}),
})
