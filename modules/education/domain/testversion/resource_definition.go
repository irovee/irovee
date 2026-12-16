package testversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "test_versions"

var ResourceDefinition = metadata.BaseResource("TestVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"test_id":                  metadata.StringField("TestID", "test_id", ""),
	"version_number":           metadata.IntField("VersionNumber", "version_number", ""),
	"title":                    metadata.StringField("Title", "title", ""),
	"slug":                     metadata.StringField("Slug", "slug", ""),
	"test_type":                metadata.StringField("TestType", "test_type", ""),
	"difficulty":               metadata.NullableStringField("Difficulty", "difficulty"),
	"duration_seconds":         metadata.IntField("DurationSeconds", "duration_seconds", "0"),
	"grace_seconds":            metadata.IntField("GraceSeconds", "grace_seconds", "0"),
	"autosubmit_enabled":       metadata.BoolField("AutosubmitEnabled", "autosubmit_enabled", "false"),
	"negative_marking_enabled": metadata.BoolField("NegativeMarkingEnabled", "negative_marking_enabled", "false"),
	"negative_marking_value":   metadata.NumericField("NegativeMarkingValue", "negative_marking_value", false),
	"retake_limit":             metadata.IntField("RetakeLimit", "retake_limit", "0"),
	"review_policy":            metadata.StringField("ReviewPolicy", "review_policy", ""),
	"selection_mode":           metadata.StringField("SelectionMode", "selection_mode", ""),
	"visibility":               metadata.StringField("Visibility", "visibility", ""),
	"published_at":             metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":             metadata.NullableStringField("PublishedBy", "published_by"),
	"snapshot_json":            metadata.JSONField("SnapshotJson", "snapshot_json"),
	"content_sha256":           metadata.StringField("ContentSha256", "content_sha256", ""),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":               metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":               metadata.NullableStringField("UpdatedBy", "updated_by"),
})
