package schemarelease

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "schema_releases"

var ResourceDefinition = metadata.BaseResource("SchemaRelease", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"app_id":            metadata.StringField("AppID", "app_id", ""),
	"binding_id":        metadata.StringField("BindingID", "binding_id", ""),
	"release_version":   metadata.BigIntField("ReleaseVersion", "release_version", false),
	"definition_digest": metadata.StringField("DefinitionDigest", "definition_digest", ""),
	"migration_digest":  metadata.StringField("MigrationDigest", "migration_digest", ""),
	"plan_json":         metadata.JSONField("PlanJson", "plan_json"),
	"state":             metadata.EnumField("State", "state", []string{"planned", "applying", "verifying", "active", "failed", "superseded"}),
	"error_code":        metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":     metadata.NullableStringField("ErrorMessage", "error_message"),
	"started_at":        metadata.NullableTimeField("StartedAt", "started_at"),
	"completed_at":      metadata.NullableTimeField("CompletedAt", "completed_at"),
	"environment_key":   metadata.StringField("EnvironmentKey", "environment_key", ""),
})
