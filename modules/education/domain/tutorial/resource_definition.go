package tutorial

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tutorials"

var ResourceDefinition = metadata.BaseResource("Tutorial", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"author_id":                     metadata.NullableStringField("AuthorID", "author_id"),
	"current_version_id":            metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"difficulty":                    metadata.NullableStringField("Difficulty", "difficulty"),
	"estimated_minutes":             metadata.IntField("EstimatedMinutes", "estimated_minutes", "0"),
	"metadata_json":                 metadata.JSONField("MetadataJson", "metadata_json"),
	"prerequisite_tutorial_ids":     metadata.JSONField("PrerequisiteTutorialIds", "prerequisite_tutorial_ids"),
	"primary_topic_id":              metadata.NullableStringField("PrimaryTopicID", "primary_topic_id"),
	"published_at":                  metadata.NullableTimeField("PublishedAt", "published_at"),
	"recommended_next_tutorial_ids": metadata.JSONField("RecommendedNextTutorialIds", "recommended_next_tutorial_ids"),
	"reviewer_id":                   metadata.NullableStringField("ReviewerID", "reviewer_id"),
	"slug":                          metadata.StringField("Slug", "slug", ""),
	"status":                        metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"subject_ids":                   metadata.JSONField("SubjectIds", "subject_ids"),
	"summary":                       metadata.TextField("Summary", "summary"),
	"tag_ids":                       metadata.JSONField("TagIds", "tag_ids"),
	"title":                         metadata.StringField("Title", "title", ""),
	"topic_ids":                     metadata.JSONField("TopicIds", "topic_ids"),
	"visibility":                    metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":                    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"repository_id":                 metadata.NullableStringField("RepositoryID", "repository_id"),
	"source_branch":                 metadata.NullableStringField("SourceBranch", "source_branch"),
	"source_commit_sha":             metadata.NullableStringField("SourceCommitSha", "source_commit_sha"),
	"source_content_key":            metadata.NullableStringField("SourceContentKey", "source_content_key"),
	"source_content_sha":            metadata.NullableStringField("SourceContentSha", "source_content_sha"),
	"source_file_path":              metadata.NullableStringField("SourceFilePath", "source_file_path"),
	"created_by":                    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                    metadata.StringField("UpdatedBy", "updated_by", ""),
	"access_tier":                   metadata.StringField("AccessTier", "access_tier", ""),
})
