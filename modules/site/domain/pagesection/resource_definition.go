package pagesection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "page_sections"

var ResourceDefinition = metadata.BaseResource("PageSection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"block_type":        metadata.StringField("BlockType", "block_type", ""),
	"data_reference":    metadata.JSONField("DataReference", "data_reference"),
	"page_id":           metadata.StringField("PageID", "page_id", ""),
	"provider_key":      metadata.NullableStringField("ProviderKey", "provider_key"),
	"publish_version":   metadata.NullableStringField("PublishVersion", "publish_version"),
	"published_at":      metadata.NullableTimeField("PublishedAt", "published_at"),
	"settings":          metadata.JSONField("Settings", "settings"),
	"site_id":           metadata.StringField("SiteID", "site_id", ""),
	"sort_order":        metadata.IntField("SortOrder", "sort_order", "0"),
	"stage":             metadata.EnumField("Stage", "stage", []string{"draft", "published", "archived"}),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"custom_block_id":   metadata.NullableStringField("CustomBlockID", "custom_block_id"),
	"theme_slot":        metadata.NullableStringField("ThemeSlot", "theme_slot"),
	"depth":             metadata.IntField("Depth", "depth", "0"),
	"parent_section_id": metadata.StringField("ParentSectionID", "parent_section_id", ""),
	"layout":            metadata.JSONField("Layout", "layout"),
})
