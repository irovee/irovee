package themecompatibility

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "theme_compatibilities"

var ResourceDefinition = metadata.BaseResource("ThemeCompatibility", TableName, map[string]metadata.FieldDefinition{
	"block_type":       metadata.StringField("BlockType", "block_type", ""),
	"data_contract":    metadata.JSONField("DataContract", "data_contract"),
	"min_runtime":      metadata.NullableStringField("MinRuntime", "min_runtime"),
	"module_key":       metadata.StringField("ModuleKey", "module_key", ""),
	"provider_key":     metadata.NullableStringField("ProviderKey", "provider_key"),
	"status":           metadata.EnumField("Status", "status", []string{"active", "deprecated", "archived"}),
	"theme_version_id": metadata.StringField("ThemeVersionID", "theme_version_id", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
})
