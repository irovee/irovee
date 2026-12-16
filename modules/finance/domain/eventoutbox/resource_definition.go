package eventoutbox

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "event_outbox"

var ResourceDefinition = metadata.BaseResource("EventOutbox", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"event_type":       metadata.StringField("EventType", "event_type", ""),
	"aggregate_type":   metadata.StringField("AggregateType", "aggregate_type", ""),
	"aggregate_id":     metadata.StringField("AggregateID", "aggregate_id", ""),
	"payload":          metadata.JSONField("Payload", "payload"),
	"status":           metadata.StringField("Status", "status", ""),
	"attempts":         metadata.IntField("Attempts", "attempts", "0"),
	"next_attempt_at":  metadata.NullableTimeField("NextAttemptAt", "next_attempt_at"),
	"worker_id":        metadata.NullableStringField("WorkerID", "worker_id"),
	"lease_expires_at": metadata.NullableTimeField("LeaseExpiresAt", "lease_expires_at"),
	"last_error":       metadata.TextField("LastError", "last_error"),
})
