package storefrontcommand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_commands"

var ResourceDefinition = metadata.BaseResource("StorefrontCommand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"session_id":     metadata.UUIDField("SessionID", "session_id", false),
	"command_id":     metadata.UUIDField("CommandID", "command_id", false),
	"command_type":   metadata.StringField("CommandType", "command_type", ""),
	"request_digest": metadata.StringField("RequestDigest", "request_digest", ""),
	"response_json":  metadata.JSONField("ResponseJson", "response_json"),
})
