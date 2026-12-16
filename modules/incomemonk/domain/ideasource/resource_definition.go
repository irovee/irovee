package ideasource

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idea_sources"

var ResourceDefinition = metadata.BaseResource("IdeaSource", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"accessed_at":  metadata.NullableTimeField("AccessedAt", "accessed_at"),
	"idea_id":      metadata.StringField("IdeaID", "idea_id", ""),
	"is_primary":   metadata.BoolField("IsPrimary", "is_primary", "false"),
	"published_at": metadata.NullableTimeField("PublishedAt", "published_at"),
	"publisher":    metadata.NullableStringField("Publisher", "publisher"),
	"source_type":  metadata.EnumField("SourceType", "source_type", []string{"government", "regulator", "company", "platform", "news", "blog", "editorial", "other"}),
	"title":        metadata.StringField("Title", "title", ""),
	"url":          metadata.StringField("Url", "url", ""),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":   metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":   metadata.StringField("UpdatedBy", "updated_by", ""),
})
