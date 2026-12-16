package customblock

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_blocks"

var ResourceDefinition = metadata.BaseResource("CustomBlock", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"block_key":        metadata.StringField("BlockKey", "block_key", ""),
	"category":         metadata.StringField("Category", "category", ""),
	"css":              metadata.TextField("Css", "css"),
	"default_settings": metadata.JSONField("DefaultSettings", "default_settings"),
	"display_name":     metadata.StringField("DisplayName", "display_name", ""),
	"html":             metadata.TextField("Html", "html"),
	"javascript":       metadata.TextField("Javascript", "javascript"),
	"settings_schema":  metadata.JSONField("SettingsSchema", "settings_schema"),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "active", "disabled"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
