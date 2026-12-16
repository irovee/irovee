package bundlebuild

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "bundle_builds"

var ResourceDefinition = metadata.BaseResource("BundleBuild", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"release_id":        metadata.StringField("ReleaseID", "release_id", ""),
	"locale_id":         metadata.StringField("LocaleID", "locale_id", ""),
	"partition_key":     metadata.NullableStringField("PartitionKey", "partition_key"),
	"bundle_profile_id": metadata.StringField("BundleProfileID", "bundle_profile_id", ""),
	"build_number":      metadata.IntField("BuildNumber", "build_number", "1"),
	"started_at":        metadata.TimeField("StartedAt", "started_at"),
	"completed_at":      metadata.NullableTimeField("CompletedAt", "completed_at"),
	"artifact_id":       metadata.NullableStringField("ArtifactID", "artifact_id"),
	"status":            metadata.StringField("Status", "status", ""),
})
