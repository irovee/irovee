package ingestionfailure

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "ingestion_failures"

var ResourceDefinition = metadata.BaseResource("IngestionFailure", TableName, map[string]metadata.FieldDefinition{
	"event_id":        metadata.TextField("EventID", "event_id"),
	"tenant_id":       metadata.LegacyTenantField(false),
	"source_module":   metadata.TextField("SourceModule", "source_module"),
	"event_type":      metadata.TextField("EventType", "event_type"),
	"event_version":   metadata.IntField("EventVersion", "event_version", ""),
	"payload_hash":    metadata.TextField("PayloadHash", "payload_hash"),
	"error_code":      metadata.TextField("ErrorCode", "error_code"),
	"error_message":   metadata.TextField("ErrorMessage", "error_message"),
	"envelope_json":   metadata.JSONField("EnvelopeJson", "envelope_json"),
	"attempts":        metadata.IntField("Attempts", "attempts", "1"),
	"first_seen_at":   metadata.TimeField("FirstSeenAt", "first_seen_at"),
	"last_seen_at":    metadata.TimeField("LastSeenAt", "last_seen_at"),
	"inbox_status":    metadata.EnumField("InboxStatus", "inbox_status", []string{"quarantined", "conflict", "unauthorized"}),
	"payload_preview": metadata.TextField("PayloadPreview", "payload_preview"),
})
