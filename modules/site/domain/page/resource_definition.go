package page

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "pages"

var ResourceDefinition = metadata.BaseResource("Page", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"layout_mode":     metadata.StringField("LayoutMode", "layout_mode", ""),
	"publish_version": metadata.NullableStringField("PublishVersion", "publish_version"),
	"published_at":    metadata.NullableTimeField("PublishedAt", "published_at"),
	"seo_metadata":    metadata.JSONField("SeoMetadata", "seo_metadata"),
	"site_id":         metadata.StringField("SiteID", "site_id", ""),
	"slug":            metadata.StringField("Slug", "slug", ""),
	"stage":           metadata.EnumField("Stage", "stage", []string{"draft", "published", "archived"}),
	"title":           metadata.StringField("Title", "title", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
})
