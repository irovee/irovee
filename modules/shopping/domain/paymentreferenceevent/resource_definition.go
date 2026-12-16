package paymentreferenceevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_reference_events"

var ResourceDefinition = metadata.BaseResource("PaymentReferenceEvent", TableName, map[string]metadata.FieldDefinition{
	"created_by":           metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":           metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":            metadata.LegacyTenantField(false),
	"payment_reference_id": metadata.StringField("PaymentReferenceID", "payment_reference_id", ""),
	"payment_provider":     metadata.StringField("PaymentProvider", "payment_provider", ""),
	"payment_intent_id":    metadata.StringField("PaymentIntentID", "payment_intent_id", ""),
	"event_id":             metadata.StringField("EventID", "event_id", ""),
	"provider_sequence":    metadata.BigIntField("ProviderSequence", "provider_sequence", false),
	"event_type":           metadata.StringField("EventType", "event_type", ""),
	"status":               metadata.EnumField("Status", "status", []string{"pending", "authorized", "paid", "failed", "voided", "partially_refunded", "refunded"}),
	"amount_cents":         metadata.BigIntField("AmountCents", "amount_cents", false),
	"currency_code":        metadata.StringField("CurrencyCode", "currency_code", ""),
	"occurred_at":          metadata.TimeField("OccurredAt", "occurred_at"),
	"processing_status":    metadata.EnumField("ProcessingStatus", "processing_status", []string{"applied", "duplicate", "ignored_stale", "rejected_invalid_transition", "rejected_mismatch"}),
	"ignored_reason":       metadata.NullableStringField("IgnoredReason", "ignored_reason"),
})
