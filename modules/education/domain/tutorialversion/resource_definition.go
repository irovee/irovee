package tutorialversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tutorial_versions"

var ResourceDefinition = metadata.BaseResource("TutorialVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"content_sha256":   metadata.StringField("ContentSha256", "content_sha256", ""),
	"difficulty":       metadata.NullableStringField("Difficulty", "difficulty"),
	"primary_topic_id": metadata.NullableStringField("PrimaryTopicID", "primary_topic_id"),
	"published_at":     metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":     metadata.NullableStringField("PublishedBy", "published_by"),
	"slug":             metadata.StringField("Slug", "slug", ""),
	"snapshot_json":    metadata.JSONField("SnapshotJson", "snapshot_json"),
	"summary":          metadata.TextField("Summary", "summary"),
	"title":            metadata.StringField("Title", "title", ""),
	"tutorial_id":      metadata.StringField("TutorialID", "tutorial_id", ""),
	"version_number":   metadata.IntField("VersionNumber", "version_number", ""),
	"visibility":       metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
