package bookmark

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "bookmarks"

var ResourceDefinition = metadata.BaseResource("Bookmark", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"learner_id":    metadata.StringField("LearnerID", "learner_id", ""),
	"content_type":  metadata.StringField("ContentType", "content_type", ""),
	"content_id":    metadata.StringField("ContentID", "content_id", ""),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
