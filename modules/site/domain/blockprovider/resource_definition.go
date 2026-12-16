package blockprovider

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "block_providers"

var ResourceDefinition = metadata.BaseResource("BlockProvider", TableName, map[string]metadata.FieldDefinition{
	"display_name":               metadata.StringField("DisplayName", "display_name", ""),
	"manifest_ref":               metadata.NullableStringField("ManifestRef", "manifest_ref"),
	"module_key":                 metadata.StringField("ModuleKey", "module_key", ""),
	"owner_type":                 metadata.EnumField("OwnerType", "owner_type", []string{"platform_module", "tenant_private", "third_party_vendor"}),
	"provider_key":               metadata.StringField("ProviderKey", "provider_key", ""),
	"required_permissions":       metadata.JSONField("RequiredPermissions", "required_permissions"),
	"review_notes":               metadata.TextField("ReviewNotes", "review_notes"),
	"status":                     metadata.EnumField("Status", "status", []string{"draft", "review", "active", "suspended", "deprecated"}),
	"supported_runtime_versions": metadata.JSONField("SupportedRuntimeVersions", "supported_runtime_versions"),
	"trust_level":                metadata.EnumField("TrustLevel", "trust_level", []string{"internal", "approved_partner", "sandboxed"}),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":                 metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                 metadata.NullableStringField("UpdatedBy", "updated_by"),
})
