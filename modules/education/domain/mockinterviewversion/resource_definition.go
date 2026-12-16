package mockinterviewversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mock_interview_versions"

var ResourceDefinition = metadata.BaseResource("MockInterviewVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"mock_interview_id":         metadata.StringField("MockInterviewID", "mock_interview_id", ""),
	"version_number":            metadata.IntField("VersionNumber", "version_number", ""),
	"interview_pack_id":         metadata.StringField("InterviewPackID", "interview_pack_id", ""),
	"interview_pack_version_id": metadata.StringField("InterviewPackVersionID", "interview_pack_version_id", ""),
	"title":                     metadata.StringField("Title", "title", ""),
	"slug":                      metadata.StringField("Slug", "slug", ""),
	"review_policy":             metadata.StringField("ReviewPolicy", "review_policy", ""),
	"visibility":                metadata.StringField("Visibility", "visibility", ""),
	"published_at":              metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":              metadata.NullableStringField("PublishedBy", "published_by"),
	"snapshot_json":             metadata.JSONField("SnapshotJson", "snapshot_json"),
	"content_sha256":            metadata.StringField("ContentSha256", "content_sha256", ""),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":                metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                metadata.NullableStringField("UpdatedBy", "updated_by"),
})
