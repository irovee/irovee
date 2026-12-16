package sitetheme

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "site_themes"

var ResourceDefinition = metadata.BaseResource("SiteTheme", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"applied_at":       metadata.NullableTimeField("AppliedAt", "applied_at"),
	"publish_version":  metadata.NullableStringField("PublishVersion", "publish_version"),
	"published_at":     metadata.NullableTimeField("PublishedAt", "published_at"),
	"site_id":          metadata.StringField("SiteID", "site_id", ""),
	"stage":            metadata.EnumField("Stage", "stage", []string{"draft", "published", "archived"}),
	"theme_id":         metadata.StringField("ThemeID", "theme_id", ""),
	"theme_version_id": metadata.StringField("ThemeVersionID", "theme_version_id", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
})
