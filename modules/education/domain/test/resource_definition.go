package test

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tests"

var ResourceDefinition = metadata.BaseResource("Test", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"author_id":                metadata.NullableStringField("AuthorID", "author_id"),
	"autosubmit_enabled":       metadata.BoolField("AutosubmitEnabled", "autosubmit_enabled", "false"),
	"current_version_id":       metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"description":              metadata.TextField("Description", "description"),
	"difficulty":               metadata.NullableStringField("Difficulty", "difficulty"),
	"duration_seconds":         metadata.IntField("DurationSeconds", "duration_seconds", "0"),
	"grace_seconds":            metadata.IntField("GraceSeconds", "grace_seconds", "0"),
	"metadata_json":            metadata.JSONField("MetadataJson", "metadata_json"),
	"negative_marking_enabled": metadata.BoolField("NegativeMarkingEnabled", "negative_marking_enabled", "false"),
	"negative_marking_value":   metadata.FloatField("NegativeMarkingValue", "negative_marking_value", false),
	"published_at":             metadata.NullableTimeField("PublishedAt", "published_at"),
	"retake_limit":             metadata.IntField("RetakeLimit", "retake_limit", "0"),
	"review_policy":            metadata.EnumField("ReviewPolicy", "review_policy", []string{"after_each_answer", "after_completion", "hidden"}),
	"reviewer_id":              metadata.NullableStringField("ReviewerID", "reviewer_id"),
	"selection_mode":           metadata.EnumField("SelectionMode", "selection_mode", []string{"fixed", "dynamic"}),
	"slug":                     metadata.StringField("Slug", "slug", ""),
	"status":                   metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"subject_ids":              metadata.JSONField("SubjectIds", "subject_ids"),
	"test_type":                metadata.EnumField("TestType", "test_type", []string{"mock", "assessment", "quiz", "exam"}),
	"title":                    metadata.StringField("Title", "title", ""),
	"topic_ids":                metadata.JSONField("TopicIds", "topic_ids"),
	"visibility":               metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":               metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":               metadata.StringField("UpdatedBy", "updated_by", ""),
	"access_tier":              metadata.StringField("AccessTier", "access_tier", ""),
})
