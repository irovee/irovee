package learningpath

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "learning_paths"

var ResourceDefinition = metadata.BaseResource("LearningPath", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"author_id":          metadata.NullableStringField("AuthorID", "author_id"),
	"current_version_id": metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"description":        metadata.TextField("Description", "description"),
	"difficulty":         metadata.NullableStringField("Difficulty", "difficulty"),
	"item_definitions":   metadata.JSONField("ItemDefinitions", "item_definitions"),
	"metadata_json":      metadata.JSONField("MetadataJson", "metadata_json"),
	"published_at":       metadata.NullableTimeField("PublishedAt", "published_at"),
	"reviewer_id":        metadata.NullableStringField("ReviewerID", "reviewer_id"),
	"slug":               metadata.StringField("Slug", "slug", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"subject_ids":        metadata.JSONField("SubjectIds", "subject_ids"),
	"title":              metadata.StringField("Title", "title", ""),
	"topic_ids":          metadata.JSONField("TopicIds", "topic_ids"),
	"visibility":         metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
	"access_tier":        metadata.StringField("AccessTier", "access_tier", ""),
})
