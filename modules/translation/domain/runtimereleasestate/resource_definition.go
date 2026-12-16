package runtimereleasestate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "runtime_release_states"

var ResourceDefinition = metadata.BaseResource("RuntimeReleaseState", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"application_id":    metadata.StringField("ApplicationID", "application_id", ""),
	"environment_id":    metadata.StringField("EnvironmentID", "environment_id", ""),
	"locale_id":         metadata.StringField("LocaleID", "locale_id", ""),
	"active_release_id": metadata.NullableStringField("ActiveReleaseID", "active_release_id"),
	"deployment_id":     metadata.NullableStringField("DeploymentID", "deployment_id"),
	"bundle_index_hash": metadata.NullableStringField("BundleIndexHash", "bundle_index_hash"),
	"activated_at":      metadata.TimeField("ActivatedAt", "activated_at"),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
})
