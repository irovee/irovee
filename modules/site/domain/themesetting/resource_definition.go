package themesetting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "theme_settings"

var ResourceDefinition = metadata.BaseResource("ThemeSetting", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"last_previewed_at": metadata.NullableTimeField("LastPreviewedAt", "last_previewed_at"),
	"publish_version":   metadata.NullableStringField("PublishVersion", "publish_version"),
	"published_at":      metadata.NullableTimeField("PublishedAt", "published_at"),
	"setting_key":       metadata.StringField("SettingKey", "setting_key", ""),
	"setting_value":     metadata.JSONField("SettingValue", "setting_value"),
	"site_id":           metadata.StringField("SiteID", "site_id", ""),
	"site_theme_id":     metadata.NullableStringField("SiteThemeID", "site_theme_id"),
	"stage":             metadata.EnumField("Stage", "stage", []string{"draft", "published", "archived"}),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
})
