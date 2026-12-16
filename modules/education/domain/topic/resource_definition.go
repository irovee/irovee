package topic

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "topics"

var ResourceDefinition = metadata.BaseResource("Topic", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"difficulty":             metadata.NullableStringField("Difficulty", "difficulty"),
	"display_order":          metadata.IntField("DisplayOrder", "display_order", "0"),
	"estimated_minutes":      metadata.IntField("EstimatedMinutes", "estimated_minutes", "0"),
	"has_published_content":  metadata.BoolField("HasPublishedContent", "has_published_content", "false"),
	"learning_objectives":    metadata.JSONField("LearningObjectives", "learning_objectives"),
	"metadata_json":          metadata.JSONField("MetadataJson", "metadata_json"),
	"name":                   metadata.StringField("Name", "name", ""),
	"parent_topic_id":        metadata.NullableStringField("ParentTopicID", "parent_topic_id"),
	"prerequisite_topic_ids": metadata.JSONField("PrerequisiteTopicIds", "prerequisite_topic_ids"),
	"slug":                   metadata.StringField("Slug", "slug", ""),
	"status":                 metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"subject_id":             metadata.StringField("SubjectID", "subject_id", ""),
	"summary":                metadata.TextField("Summary", "summary"),
	"visibility":             metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
	"access_tier":            metadata.StringField("AccessTier", "access_tier", ""),
})
