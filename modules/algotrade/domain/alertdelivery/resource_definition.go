package alertdelivery

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "alert_deliveries"

var ResourceDefinition = metadata.BaseResource("AlertDelivery", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"data":           metadata.JSONField("Data", "data"),
	"status":         metadata.EnumField("Status", "status", []string{"queued", "sending", "delivered", "failed", "canceled"}),
	"created_by":     metadata.TextField("CreatedBy", "created_by"),
	"updated_by":     metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"alert_event_id": metadata.StringField("AlertEventID", "alert_event_id", ""),
	"alert_rule_id":  metadata.NullableStringField("AlertRuleID", "alert_rule_id"),
	"attempt_count":  metadata.IntField("AttemptCount", "attempt_count", "0"),
	"channel":        metadata.EnumField("Channel", "channel", []string{"push", "email", "sms", "telegram", "whatsapp"}),
	"delivered_at":   metadata.NullableTimeField("DeliveredAt", "delivered_at"),
	"destination":    metadata.StringField("Destination", "destination", ""),
	"failure_reason": metadata.NullableStringField("FailureReason", "failure_reason"),
	"provider":       metadata.NullableStringField("Provider", "provider"),
	"provider_ref":   metadata.NullableStringField("ProviderRef", "provider_ref"),
	"queued_at":      metadata.NullableTimeField("QueuedAt", "queued_at"),
	"sent_at":        metadata.NullableTimeField("SentAt", "sent_at"),
})
