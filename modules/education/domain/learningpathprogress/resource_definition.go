package learningpathprogress

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "learning_path_progress"

var ResourceDefinition = metadata.BaseResource("LearningPathProgress", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"enrollment_id":         metadata.StringField("EnrollmentID", "enrollment_id", ""),
	"learner_id":            metadata.StringField("LearnerID", "learner_id", ""),
	"item_id":               metadata.StringField("ItemID", "item_id", ""),
	"item_index":            metadata.IntField("ItemIndex", "item_index", "0"),
	"content_type":          metadata.StringField("ContentType", "content_type", ""),
	"content_id":            metadata.StringField("ContentID", "content_id", ""),
	"subject_ids":           metadata.JSONField("SubjectIds", "subject_ids"),
	"topic_ids":             metadata.JSONField("TopicIds", "topic_ids"),
	"prerequisite_item_ids": metadata.JSONField("PrerequisiteItemIds", "prerequisite_item_ids"),
	"status":                metadata.StringField("Status", "status", ""),
	"completion_json":       metadata.JSONField("CompletionJson", "completion_json"),
	"last_activity_at":      metadata.NullableTimeField("LastActivityAt", "last_activity_at"),
	"completed_at":          metadata.NullableTimeField("CompletedAt", "completed_at"),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
