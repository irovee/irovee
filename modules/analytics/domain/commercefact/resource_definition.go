package commercefact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_facts"

var ResourceDefinition = metadata.BaseResource("CommerceFact", TableName, map[string]metadata.FieldDefinition{
	"event_id":       metadata.TextField("EventID", "event_id"),
	"tenant_id":      metadata.LegacyTenantField(false),
	"source_module":  metadata.TextField("SourceModule", "source_module"),
	"event_type":     metadata.TextField("EventType", "event_type"),
	"event_version":  metadata.IntField("EventVersion", "event_version", ""),
	"occurred_at":    metadata.TimeField("OccurredAt", "occurred_at"),
	"correlation_id": metadata.TextField("CorrelationID", "correlation_id"),
	"causation_id":   metadata.TextField("CausationID", "causation_id"),
	"metric_key":     metadata.EnumField("MetricKey", "metric_key", []string{"checkout_conversion", "promotion_decision", "payment_authorization", "payment_capture", "return_refund", "invoice_allocation", "accounting_posting", "fulfillment_duration", "cancellation_stage", "notification_acceptance", "notification_delivery"}),
	"status":         metadata.TextField("Status", "status"),
	"subject_ref":    metadata.TextField("SubjectRef", "subject_ref"),
	"payload_digest": metadata.StringField("PayloadDigest", "payload_digest", ""),
	"source_data":    metadata.JSONField("SourceData", "source_data"),
	"received_at":    metadata.TimeField("ReceivedAt", "received_at"),
})
