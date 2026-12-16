package tutorialsection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tutorial_sections"

var ResourceDefinition = metadata.BaseResource("TutorialSection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"body":           metadata.TextField("Body", "body"),
	"code_language":  metadata.NullableStringField("CodeLanguage", "code_language"),
	"content_sha256": metadata.NullableStringField("ContentSha256", "content_sha256"),
	"display_order":  metadata.IntField("DisplayOrder", "display_order", "0"),
	"metadata_json":  metadata.JSONField("MetadataJson", "metadata_json"),
	"search_text":    metadata.TextField("SearchText", "search_text"),
	"section_type":   metadata.EnumField("SectionType", "section_type", []string{"text", "markdown", "code", "diagram", "example", "summary", "reference", "callout"}),
	"title":          metadata.NullableStringField("Title", "title"),
	"tutorial_id":    metadata.StringField("TutorialID", "tutorial_id", ""),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
