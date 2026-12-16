package book

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "books"

var ResourceDefinition = metadata.BaseResource("Book", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"body":          metadata.TextField("Body", "body"),
	"branch":        metadata.NullableStringField("Branch", "branch"),
	"commit_sha":    metadata.NullableStringField("CommitSha", "commit_sha"),
	"content_key":   metadata.NullableStringField("ContentKey", "content_key"),
	"content_sha":   metadata.NullableStringField("ContentSha", "content_sha"),
	"file_path":     metadata.NullableStringField("FilePath", "file_path"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"repository_id": metadata.NullableStringField("RepositoryID", "repository_id"),
	"slug":          metadata.StringField("Slug", "slug", ""),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"subject_id":    metadata.StringField("SubjectID", "subject_id", ""),
	"summary":       metadata.TextField("Summary", "summary"),
	"tag_ids":       metadata.JSONField("TagIds", "tag_ids"),
	"title":         metadata.StringField("Title", "title", ""),
	"topic_ids":     metadata.JSONField("TopicIds", "topic_ids"),
	"visibility":    metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
	"access_tier":   metadata.StringField("AccessTier", "access_tier", ""),
})
