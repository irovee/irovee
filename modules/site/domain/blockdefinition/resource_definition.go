package blockdefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "block_definitions"

var ResourceDefinition = metadata.BaseResource("BlockDefinition", TableName, map[string]metadata.FieldDefinition{
	"block_type":             metadata.StringField("BlockType", "block_type", ""),
	"category":               metadata.StringField("Category", "category", ""),
	"compatible_modules":     metadata.JSONField("CompatibleModules", "compatible_modules"),
	"compatible_theme_slots": metadata.JSONField("CompatibleThemeSlots", "compatible_theme_slots"),
	"config_schema_ref":      metadata.StringField("ConfigSchemaRef", "config_schema_ref", ""),
	"data_resolver_key":      metadata.StringField("DataResolverKey", "data_resolver_key", ""),
	"description":            metadata.TextField("Description", "description"),
	"display_name":           metadata.StringField("DisplayName", "display_name", ""),
	"pricing_model":          metadata.EnumField("PricingModel", "pricing_model", []string{"free", "paid", "private", "included"}),
	"provider_key":           metadata.StringField("ProviderKey", "provider_key", ""),
	"renderer_contract_ref":  metadata.StringField("RendererContractRef", "renderer_contract_ref", ""),
	"required_permissions":   metadata.JSONField("RequiredPermissions", "required_permissions"),
	"status":                 metadata.EnumField("Status", "status", []string{"draft", "active", "deprecated", "disabled"}),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":             metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":             metadata.NullableStringField("UpdatedBy", "updated_by"),
})
