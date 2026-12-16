package environmentstorageroute

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "environment_storage_routes"

var ResourceDefinition = metadata.BaseResource("EnvironmentStorageRoute", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"app_id":            metadata.StringField("AppID", "app_id", ""),
	"environment_key":   metadata.StringField("EnvironmentKey", "environment_key", ""),
	"mode":              metadata.EnumField("Mode", "mode", []string{"hosted", "customer_postgres"}),
	"active_cutover_id": metadata.NullableStringField("ActiveCutoverID", "active_cutover_id"),
	"write_fenced":      metadata.BoolField("WriteFenced", "write_fenced", "false"),
	"version":           metadata.BigIntField("Version", "version", false),
})
