package storefrontactioncommand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_action_commands"

var ResourceDefinition = metadata.BaseResource("StorefrontActionCommand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"action_id":      metadata.UUIDField("ActionID", "action_id", false),
	"session_ref":    metadata.StringField("SessionRef", "session_ref", ""),
	"request_digest": metadata.StringField("RequestDigest", "request_digest", ""),
	"kind":           metadata.EnumField("Kind", "kind", []string{"select", "resume"}),
	"response_json":  metadata.JSONField("ResponseJson", "response_json"),
})
