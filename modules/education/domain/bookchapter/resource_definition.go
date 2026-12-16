package bookchapter

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "book_chapters"

var ResourceDefinition = metadata.BaseResource("BookChapter", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"body":          metadata.TextField("Body", "body"),
	"book_id":       metadata.StringField("BookID", "book_id", ""),
	"branch":        metadata.NullableStringField("Branch", "branch"),
	"chapter_key":   metadata.NullableStringField("ChapterKey", "chapter_key"),
	"commit_sha":    metadata.NullableStringField("CommitSha", "commit_sha"),
	"content_key":   metadata.NullableStringField("ContentKey", "content_key"),
	"content_sha":   metadata.NullableStringField("ContentSha", "content_sha"),
	"file_path":     metadata.NullableStringField("FilePath", "file_path"),
	"includes_json": metadata.JSONField("IncludesJson", "includes_json"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"order":         metadata.IntField("Order", "order", ""),
	"repository_id": metadata.NullableStringField("RepositoryID", "repository_id"),
	"slug":          metadata.StringField("Slug", "slug", ""),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"title":         metadata.StringField("Title", "title", ""),
	"visibility":    metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
	"access_tier":   metadata.StringField("AccessTier", "access_tier", ""),
})
