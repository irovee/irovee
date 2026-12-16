package portablefunction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portable_functions"

var ResourceDefinition = metadata.BaseResource("PortableFunction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"app_id":          metadata.StringField("AppID", "app_id", ""),
	"function_key":    metadata.StringField("FunctionKey", "function_key", ""),
	"current_version": metadata.IntField("CurrentVersion", "current_version", "1"),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "in_review", "published", "retired"}),
	"version":         metadata.BigIntField("Version", "version", false),
})
