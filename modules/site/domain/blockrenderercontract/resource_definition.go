package blockrenderercontract

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "block_renderer_contracts"

var ResourceDefinition = metadata.BaseResource("BlockRendererContract", TableName, map[string]metadata.FieldDefinition{
	"component_ref":    metadata.StringField("ComponentRef", "component_ref", ""),
	"contract_key":     metadata.StringField("ContractKey", "contract_key", ""),
	"provider_key":     metadata.StringField("ProviderKey", "provider_key", ""),
	"renderer_mode":    metadata.EnumField("RendererMode", "renderer_mode", []string{"site_runtime_component", "module_runtime_component", "server_rendered_fragment"}),
	"runtime_version":  metadata.StringField("RuntimeVersion", "runtime_version", ""),
	"security_profile": metadata.JSONField("SecurityProfile", "security_profile"),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "active", "deprecated", "disabled"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
})
