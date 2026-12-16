package commerceacceptance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_acceptances"

var ResourceDefinition = metadata.BaseResource("CommerceAcceptance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"command_id":        metadata.UUIDField("CommandID", "command_id", false),
	"source_event_id":   metadata.UUIDField("SourceEventID", "source_event_id", false),
	"source_module":     metadata.TextField("SourceModule", "source_module"),
	"source_event_type": metadata.TextField("SourceEventType", "source_event_type"),
	"source_version":    metadata.IntField("SourceVersion", "source_version", ""),
	"aggregate_ref":     metadata.TextField("AggregateRef", "aggregate_ref"),
	"customer_ref":      metadata.TextField("CustomerRef", "customer_ref"),
	"recipient_ref":     metadata.TextField("RecipientRef", "recipient_ref"),
	"communication_ref": metadata.TextField("CommunicationRef", "communication_ref"),
	"correlation_id":    metadata.UUIDField("CorrelationID", "correlation_id", false),
	"causation_id":      metadata.UUIDField("CausationID", "causation_id", false),
	"template_key":      metadata.TextField("TemplateKey", "template_key"),
	"locale":            metadata.TextField("Locale", "locale"),
	"variables":         metadata.JSONField("Variables", "variables"),
	"input_digest":      metadata.TextField("InputDigest", "input_digest"),
	"notification_id":   metadata.UUIDField("NotificationID", "notification_id", false),
	"send_job_id":       metadata.UUIDField("SendJobID", "send_job_id", false),
	"status":            metadata.EnumField("Status", "status", []string{"accepted_pending_recipient", "queued"}),
	"resolved_at":       metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"delivery_ref":      metadata.TextField("DeliveryRef", "delivery_ref"),
	"resolution_locale": metadata.NullableStringField("ResolutionLocale", "resolution_locale"),
})
