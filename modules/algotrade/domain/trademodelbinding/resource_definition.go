package trademodelbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_model_bindings"

var ResourceDefinition = metadata.BaseResource("TradeModelBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"binding_key":        metadata.TextField("BindingKey", "binding_key"),
	"input_schema_ref":   metadata.TextField("InputSchemaRef", "input_schema_ref"),
	"model_ref":          metadata.TextField("ModelRef", "model_ref"),
	"model_version_ref":  metadata.TextField("ModelVersionRef", "model_version_ref"),
	"output_schema_ref":  metadata.TextField("OutputSchemaRef", "output_schema_ref"),
	"policy_ref":         metadata.TextField("PolicyRef", "policy_ref"),
	"prompt_version_ref": metadata.TextField("PromptVersionRef", "prompt_version_ref"),
	"version":            metadata.IntField("Version", "version", ""),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
