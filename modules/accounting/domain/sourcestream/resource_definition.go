package sourcestream

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "source_streams"

var ResourceDefinition = metadata.BaseResource("SourceStream", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"source_module":      metadata.StringField("SourceModule", "source_module", ""),
	"stream_code":        metadata.StringField("StreamCode", "stream_code", ""),
	"event_type":         metadata.StringField("EventType", "event_type", ""),
	"event_version":      metadata.IntField("EventVersion", "event_version", ""),
	"control_account_id": metadata.UUIDField("ControlAccountID", "control_account_id", false),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "suspended", "retired"}),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"version":            metadata.BigIntField("Version", "version", false),
})
