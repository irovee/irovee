package contenttopic

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "content_topics"

var ResourceDefinition = metadata.BaseResource("ContentTopic", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"content_id":    metadata.StringField("ContentID", "content_id", ""),
	"content_type":  metadata.EnumField("ContentType", "content_type", []string{"tutorial", "question", "test", "interview_pack", "mock_interview", "learning_path"}),
	"is_primary":    metadata.BoolField("IsPrimary", "is_primary", "false"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"topic_id":      metadata.StringField("TopicID", "topic_id", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
