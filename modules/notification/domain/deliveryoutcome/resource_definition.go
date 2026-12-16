package deliveryoutcome

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "delivery_outcomes"

var ResourceDefinition = metadata.BaseResource("DeliveryOutcome", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"request_ref":             metadata.StringField("RequestRef", "request_ref", ""),
	"communication_ref":       metadata.StringField("CommunicationRef", "communication_ref", ""),
	"send_job_ref":            metadata.StringField("SendJobRef", "send_job_ref", ""),
	"notification_ref":        metadata.StringField("NotificationRef", "notification_ref", ""),
	"outcome":                 metadata.EnumField("Outcome", "outcome", []string{"succeeded", "failed", "recoverable_unknown", "dead_lettered"}),
	"attempt":                 metadata.IntField("Attempt", "attempt", ""),
	"reason_code":             metadata.StringField("ReasonCode", "reason_code", ""),
	"provider_summary_digest": metadata.StringField("ProviderSummaryDigest", "provider_summary_digest", ""),
	"correlation_id":          metadata.UUIDField("CorrelationID", "correlation_id", false),
	"causation_id":            metadata.UUIDField("CausationID", "causation_id", false),
	"event_id":                metadata.UUIDField("EventID", "event_id", false),
	"audit_event_id":          metadata.UUIDField("AuditEventID", "audit_event_id", false),
	"occurred_at":             metadata.TimeField("OccurredAt", "occurred_at"),
})
