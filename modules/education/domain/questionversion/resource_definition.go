package questionversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "question_versions"

var ResourceDefinition = metadata.BaseResource("QuestionVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"answer_key_sha256": metadata.NullableStringField("AnswerKeySha256", "answer_key_sha256"),
	"content_sha256":    metadata.StringField("ContentSha256", "content_sha256", ""),
	"difficulty":        metadata.NullableStringField("Difficulty", "difficulty"),
	"experience_level":  metadata.NullableStringField("ExperienceLevel", "experience_level"),
	"primary_topic_id":  metadata.NullableStringField("PrimaryTopicID", "primary_topic_id"),
	"prompt":            metadata.TextField("Prompt", "prompt"),
	"published_at":      metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":      metadata.NullableStringField("PublishedBy", "published_by"),
	"question_id":       metadata.StringField("QuestionID", "question_id", ""),
	"question_type":     metadata.EnumField("QuestionType", "question_type", []string{"mcq", "multiple_select", "true_false", "short_answer", "long_answer", "coding", "debugging", "fill_in_blank", "system_design", "behavioral", "hr", "aptitude", "reasoning", "case_study"}),
	"redacted_json":     metadata.JSONField("RedactedJson", "redacted_json"),
	"snapshot_json":     metadata.JSONField("SnapshotJson", "snapshot_json"),
	"version_number":    metadata.IntField("VersionNumber", "version_number", ""),
	"visibility":        metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
})
