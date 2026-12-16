package callbackreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "callback_receipts"

var ResourceDefinition = metadata.BaseResource("CallbackReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"provider_account_id":      metadata.UUIDField("ProviderAccountID", "provider_account_id", false),
	"provider_event_id":        metadata.StringField("ProviderEventID", "provider_event_id", ""),
	"provider_event_type":      metadata.StringField("ProviderEventType", "provider_event_type", ""),
	"provider_event_version":   metadata.IntField("ProviderEventVersion", "provider_event_version", ""),
	"payload_sha256":           metadata.StringField("PayloadSha256", "payload_sha256", ""),
	"payload_object_reference": metadata.NullableStringField("PayloadObjectReference", "payload_object_reference"),
	"status":                   metadata.EnumField("Status", "status", []string{"reserved", "processed", "failed", "dead_lettered"}),
	"attempt_count":            metadata.IntField("AttemptCount", "attempt_count", "1"),
	"occurred_at":              metadata.TimeField("OccurredAt", "occurred_at"),
	"received_at":              metadata.TimeField("ReceivedAt", "received_at"),
	"processed_at":             metadata.NullableTimeField("ProcessedAt", "processed_at"),
	"failed_at":                metadata.NullableTimeField("FailedAt", "failed_at"),
	"next_retry_at":            metadata.NullableTimeField("NextRetryAt", "next_retry_at"),
	"last_failure_code":        metadata.StringField("LastFailureCode", "last_failure_code", ""),
	"diagnostics":              metadata.JSONField("Diagnostics", "diagnostics"),
})
