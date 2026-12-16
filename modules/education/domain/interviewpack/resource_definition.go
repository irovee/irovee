package interviewpack

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "interview_packs"

var ResourceDefinition = metadata.BaseResource("InterviewPack", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"author_id":          metadata.NullableStringField("AuthorID", "author_id"),
	"company_ids":        metadata.JSONField("CompanyIds", "company_ids"),
	"current_version_id": metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"description":        metadata.TextField("Description", "description"),
	"difficulty":         metadata.NullableStringField("Difficulty", "difficulty"),
	"experience_level":   metadata.NullableStringField("ExperienceLevel", "experience_level"),
	"metadata_json":      metadata.JSONField("MetadataJson", "metadata_json"),
	"published_at":       metadata.NullableTimeField("PublishedAt", "published_at"),
	"reviewer_id":        metadata.NullableStringField("ReviewerID", "reviewer_id"),
	"role_ids":           metadata.JSONField("RoleIds", "role_ids"),
	"round_definitions":  metadata.JSONField("RoundDefinitions", "round_definitions"),
	"slug":               metadata.StringField("Slug", "slug", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"subject_ids":        metadata.JSONField("SubjectIds", "subject_ids"),
	"title":              metadata.StringField("Title", "title", ""),
	"topic_ids":          metadata.JSONField("TopicIds", "topic_ids"),
	"visibility":         metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
