package outboxterminalfailure

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "outbox_terminal_failures"

var ResourceDefinition = metadata.BaseResource("OutboxTerminalFailure", TableName, map[string]metadata.FieldDefinition{
	"module_name":             metadata.TextField("ModuleName", "module_name"),
	"tenant_id":               metadata.LegacyTenantField(false),
	"outbox_id":               metadata.TextField("OutboxID", "outbox_id"),
	"event_id":                metadata.TextField("EventID", "event_id"),
	"event_type":              metadata.TextField("EventType", "event_type"),
	"event_version":           metadata.IntField("EventVersion", "event_version", ""),
	"aggregate_id":            metadata.TextField("AggregateID", "aggregate_id"),
	"attempt":                 metadata.IntField("Attempt", "attempt", ""),
	"error_digest":            metadata.StringField("ErrorDigest", "error_digest", ""),
	"failed_at":               metadata.TimeField("FailedAt", "failed_at"),
	"reconciliation_event_id": metadata.TextField("ReconciliationEventID", "reconciliation_event_id"),
})
