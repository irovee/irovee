package webhookevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "webhook_events"

var ResourceDefinition = metadata.BaseResource("WebhookEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"provider_account_id":   metadata.StringField("ProviderAccountID", "provider_account_id", ""),
	"provider_account_code": metadata.StringField("ProviderAccountCode", "provider_account_code", ""),
	"provider_event_id":     metadata.StringField("ProviderEventID", "provider_event_id", ""),
	"event_type":            metadata.StringField("EventType", "event_type", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"raw_payload_hash":      metadata.StringField("RawPayloadHash", "raw_payload_hash", ""),
	"redacted_payload":      metadata.JSONField("RedactedPayload", "redacted_payload"),
	"received_at":           metadata.TimeField("ReceivedAt", "received_at"),
})
