package conversation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "conversations"

var ResourceDefinition = metadata.BaseResource("Conversation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"case_id":             metadata.UUIDField("CaseID", "case_id", false),
	"channel":             metadata.StringField("Channel", "channel", ""),
	"external_thread_ref": metadata.NullableStringField("ExternalThreadRef", "external_thread_ref"),
	"status":              metadata.StringField("Status", "status", ""),
	"version":             metadata.BigIntField("Version", "version", false),
})
