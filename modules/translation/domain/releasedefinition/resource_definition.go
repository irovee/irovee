package releasedefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "release_definitions"

var ResourceDefinition = metadata.BaseResource("ReleaseDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"application_id":     metadata.StringField("ApplicationID", "application_id", ""),
	"release_key":        metadata.StringField("ReleaseKey", "release_key", ""),
	"environment":        metadata.StringField("Environment", "environment", ""),
	"bundle_profile_id":  metadata.NullableStringField("BundleProfileID", "bundle_profile_id"),
	"locale_policy_id":   metadata.NullableStringField("LocalePolicyID", "locale_policy_id"),
	"source_snapshot_id": metadata.NullableStringField("SourceSnapshotID", "source_snapshot_id"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
