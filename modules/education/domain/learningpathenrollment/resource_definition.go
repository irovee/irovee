package learningpathenrollment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "learning_path_enrollments"

var ResourceDefinition = metadata.BaseResource("LearningPathEnrollment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"learning_path_id":         metadata.StringField("LearningPathID", "learning_path_id", ""),
	"learning_path_version_id": metadata.StringField("LearningPathVersionID", "learning_path_version_id", ""),
	"learner_id":               metadata.StringField("LearnerID", "learner_id", ""),
	"status":                   metadata.StringField("Status", "status", ""),
	"progress_percent":         metadata.NumericField("ProgressPercent", "progress_percent", false),
	"completed_count":          metadata.IntField("CompletedCount", "completed_count", "0"),
	"total_count":              metadata.IntField("TotalCount", "total_count", "0"),
	"last_item_id":             metadata.NullableStringField("LastItemID", "last_item_id"),
	"started_at":               metadata.TimeField("StartedAt", "started_at"),
	"last_activity_at":         metadata.NullableTimeField("LastActivityAt", "last_activity_at"),
	"completed_at":             metadata.NullableTimeField("CompletedAt", "completed_at"),
	"metadata_json":            metadata.JSONField("MetadataJson", "metadata_json"),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
