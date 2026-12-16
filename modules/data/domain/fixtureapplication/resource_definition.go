package fixtureapplication

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fixture_applications"

var ResourceDefinition = metadata.BaseResource("FixtureApplication", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"app_id":                  metadata.StringField("AppID", "app_id", ""),
	"environment_key":         metadata.StringField("EnvironmentKey", "environment_key", ""),
	"fixture_pack_version_id": metadata.StringField("FixturePackVersionID", "fixture_pack_version_id", ""),
	"operation_id":            metadata.StringField("OperationID", "operation_id", ""),
	"source_environment_key":  metadata.StringField("SourceEnvironmentKey", "source_environment_key", ""),
	"state":                   metadata.EnumField("State", "state", []string{"pending", "running", "succeeded", "failed", "cancelled"}),
	"record_count":            metadata.BigIntField("RecordCount", "record_count", false),
	"result_digest":           metadata.NullableStringField("ResultDigest", "result_digest"),
	"completed_at":            metadata.NullableTimeField("CompletedAt", "completed_at"),
})
