package question

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "questions"

var ResourceDefinition = metadata.BaseResource("Question", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"answer_key":          metadata.JSONField("AnswerKey", "answer_key"),
	"author_id":           metadata.NullableStringField("AuthorID", "author_id"),
	"company_ids":         metadata.JSONField("CompanyIds", "company_ids"),
	"current_version_id":  metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"difficulty":          metadata.NullableStringField("Difficulty", "difficulty"),
	"estimated_seconds":   metadata.IntField("EstimatedSeconds", "estimated_seconds", "0"),
	"experience_level":    metadata.NullableStringField("ExperienceLevel", "experience_level"),
	"hints":               metadata.JSONField("Hints", "hints"),
	"learner_answer_view": metadata.JSONField("LearnerAnswerView", "learner_answer_view"),
	"metadata_json":       metadata.JSONField("MetadataJson", "metadata_json"),
	"primary_topic_id":    metadata.NullableStringField("PrimaryTopicID", "primary_topic_id"),
	"prompt":              metadata.TextField("Prompt", "prompt"),
	"published_at":        metadata.NullableTimeField("PublishedAt", "published_at"),
	"question_type":       metadata.EnumField("QuestionType", "question_type", []string{"mcq", "multiple_select", "true_false", "short_answer", "long_answer", "coding", "debugging", "fill_in_blank", "system_design", "behavioral", "hr", "aptitude", "reasoning", "case_study"}),
	"reviewer_id":         metadata.NullableStringField("ReviewerID", "reviewer_id"),
	"role_ids":            metadata.JSONField("RoleIds", "role_ids"),
	"rubric":              metadata.JSONField("Rubric", "rubric"),
	"solution":            metadata.JSONField("Solution", "solution"),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"subject_ids":         metadata.JSONField("SubjectIds", "subject_ids"),
	"tag_ids":             metadata.JSONField("TagIds", "tag_ids"),
	"topic_ids":           metadata.JSONField("TopicIds", "topic_ids"),
	"visibility":          metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"repository_id":       metadata.NullableStringField("RepositoryID", "repository_id"),
	"source_branch":       metadata.NullableStringField("SourceBranch", "source_branch"),
	"source_commit_sha":   metadata.NullableStringField("SourceCommitSha", "source_commit_sha"),
	"source_content_key":  metadata.NullableStringField("SourceContentKey", "source_content_key"),
	"source_content_sha":  metadata.NullableStringField("SourceContentSha", "source_content_sha"),
	"source_file_path":    metadata.NullableStringField("SourceFilePath", "source_file_path"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
	"access_tier":         metadata.StringField("AccessTier", "access_tier", ""),
})
