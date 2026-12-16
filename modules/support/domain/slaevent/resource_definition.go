package slaevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sla_events"

var ResourceDefinition = metadata.BaseResource("SlaEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"sla_clock_id": metadata.UUIDField("SlaClockID", "sla_clock_id", false),
	"event_type":   metadata.StringField("EventType", "event_type", ""),
	"reason_code":  metadata.NullableStringField("ReasonCode", "reason_code"),
	"occurred_at":  metadata.TimeField("OccurredAt", "occurred_at"),
	"version":      metadata.BigIntField("Version", "version", false),
})
