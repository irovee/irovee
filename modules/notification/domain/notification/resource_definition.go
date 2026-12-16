package notification

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "notifications"

var ResourceDefinition = metadata.BaseResource("Notification", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"template_id":   metadata.NullableStringField("TemplateID", "template_id"),
	"provider_id":   metadata.NullableStringField("ProviderID", "provider_id"),
	"channel":       metadata.StringField("Channel", "channel", ""),
	"recipient":     metadata.StringField("Recipient", "recipient", ""),
	"subject":       metadata.NullableStringField("Subject", "subject"),
	"body":          metadata.TextField("Body", "body"),
	"payload":       metadata.JSONField("Payload", "payload"),
	"status":        metadata.StringField("Status", "status", ""),
	"error_message": metadata.TextField("ErrorMessage", "error_message"),
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
	"scheduled_at":  metadata.NullableTimeField("ScheduledAt", "scheduled_at"),
	"sent_at":       metadata.NullableTimeField("SentAt", "sent_at"),
	"delivered_at":  metadata.NullableTimeField("DeliveredAt", "delivered_at"),
	"class":         metadata.NullableStringField("Class", "class"),
	"topic":         metadata.NullableStringField("Topic", "topic"),
	"priority":      metadata.NullableStringField("Priority", "priority"),
	"user_ref":      metadata.NullableStringField("UserRef", "user_ref"),
	"contact_id":    metadata.NullableStringField("ContactID", "contact_id"),
	"source_module": metadata.NullableStringField("SourceModule", "source_module"),
	"source_ref":    metadata.NullableStringField("SourceRef", "source_ref"),
	"read_at":       metadata.NullableTimeField("ReadAt", "read_at"),
	"dismissed_at":  metadata.NullableTimeField("DismissedAt", "dismissed_at"),
	"archived_at":   metadata.NullableTimeField("ArchivedAt", "archived_at"),
	"expires_at":    metadata.NullableTimeField("ExpiresAt", "expires_at"),
})
