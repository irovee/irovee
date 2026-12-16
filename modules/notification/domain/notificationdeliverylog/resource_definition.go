package notificationdeliverylog

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "delivery_logs"

var ResourceDefinition = metadata.BaseResource("NotificationDeliveryLog", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"notification_id":     metadata.StringField("NotificationID", "notification_id", ""),
	"channel":             metadata.StringField("Channel", "channel", ""),
	"status":              metadata.StringField("Status", "status", ""),
	"error_message":       metadata.TextField("ErrorMessage", "error_message"),
	"metadata":            metadata.JSONField("Metadata", "metadata"),
	"created_by":          metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":          metadata.NullableStringField("UpdatedBy", "updated_by"),
	"sent_at":             metadata.NullableTimeField("SentAt", "sent_at"),
	"delivered_at":        metadata.NullableTimeField("DeliveredAt", "delivered_at"),
	"provider_id":         metadata.NullableStringField("ProviderID", "provider_id"),
	"provider_message_id": metadata.NullableStringField("ProviderMessageID", "provider_message_id"),
	"request_snapshot":    metadata.JSONField("RequestSnapshot", "request_snapshot"),
	"response_snapshot":   metadata.JSONField("ResponseSnapshot", "response_snapshot"),
})
