package blockconfigschema

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "block_config_schemas"

var ResourceDefinition = metadata.BaseResource("BlockConfigSchema", TableName, map[string]metadata.FieldDefinition{
	"forbidden_patterns": metadata.JSONField("ForbiddenPatterns", "forbidden_patterns"),
	"provider_key":       metadata.StringField("ProviderKey", "provider_key", ""),
	"schema_body":        metadata.JSONField("SchemaBody", "schema_body"),
	"schema_format":      metadata.EnumField("SchemaFormat", "schema_format", []string{"json_schema"}),
	"schema_key":         metadata.StringField("SchemaKey", "schema_key", ""),
	"schema_version":     metadata.StringField("SchemaVersion", "schema_version", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "deprecated", "disabled"}),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
})
