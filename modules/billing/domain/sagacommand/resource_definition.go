package sagacommand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "saga_commands"

var ResourceDefinition = metadata.BaseResource("SagaCommand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"event_id":       metadata.StringField("EventID", "event_id", ""),
	"run_id":         metadata.UUIDField("RunID", "run_id", false),
	"command_type":   metadata.StringField("CommandType", "command_type", ""),
	"command_digest": metadata.StringField("CommandDigest", "command_digest", ""),
})
