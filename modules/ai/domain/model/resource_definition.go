package model

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "models"

var ResourceDefinition = metadata.BaseResource("Model", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"capabilities":               metadata.JSONField("Capabilities", "capabilities"),
	"display_name":               metadata.StringField("DisplayName", "display_name", ""),
	"max_output_tokens":          metadata.BigIntField("MaxOutputTokens", "max_output_tokens", false),
	"model_code":                 metadata.StringField("ModelCode", "model_code", ""),
	"provider_id":                metadata.UUIDField("ProviderID", "provider_id", false),
	"status":                     metadata.EnumField("Status", "status", []string{"draft", "active", "disabled", "retired"}),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"embedding_dimension":        metadata.NullableIntField("EmbeddingDimension", "embedding_dimension"),
	"knowledge_cutoff_date":      metadata.NullableTimeField("KnowledgeCutoffDate", "knowledge_cutoff_date"),
	"max_input_tokens":           metadata.BigIntField("MaxInputTokens", "max_input_tokens", true),
	"metadata":                   metadata.JSONField("Metadata", "metadata"),
	"model_type":                 metadata.NullableStringField("ModelType", "model_type"),
	"retired_at":                 metadata.NullableTimeField("RetiredAt", "retired_at"),
	"supports_audio":             metadata.NullableBoolField("SupportsAudio", "supports_audio"),
	"supports_batch":             metadata.NullableBoolField("SupportsBatch", "supports_batch"),
	"supports_reasoning":         metadata.NullableBoolField("SupportsReasoning", "supports_reasoning"),
	"supports_streaming":         metadata.NullableBoolField("SupportsStreaming", "supports_streaming"),
	"supports_structured_output": metadata.NullableBoolField("SupportsStructuredOutput", "supports_structured_output"),
	"supports_tools":             metadata.NullableBoolField("SupportsTools", "supports_tools"),
	"supports_vision":            metadata.NullableBoolField("SupportsVision", "supports_vision"),
})
