package learningpathversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "learning_path_versions"

var ResourceDefinition = metadata.BaseResource("LearningPathVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"learning_path_id": metadata.StringField("LearningPathID", "learning_path_id", ""),
	"version_number":   metadata.IntField("VersionNumber", "version_number", ""),
	"title":            metadata.StringField("Title", "title", ""),
	"slug":             metadata.StringField("Slug", "slug", ""),
	"description":      metadata.TextField("Description", "description"),
	"difficulty":       metadata.NullableStringField("Difficulty", "difficulty"),
	"visibility":       metadata.StringField("Visibility", "visibility", ""),
	"published_at":     metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":     metadata.NullableStringField("PublishedBy", "published_by"),
	"snapshot_json":    metadata.JSONField("SnapshotJson", "snapshot_json"),
	"content_sha256":   metadata.StringField("ContentSha256", "content_sha256", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
})
