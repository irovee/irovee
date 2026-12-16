package event

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "events"

var ResourceDefinition = metadata.BaseResource("Event", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"notification_id":     metadata.StringField("NotificationID", "notification_id", ""),
	"event_type":          metadata.StringField("EventType", "event_type", ""),
	"metadata":            metadata.JSONField("Metadata", "metadata"),
	"created_by":          metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":          metadata.NullableStringField("UpdatedBy", "updated_by"),
	"occurred_at":         metadata.NullableTimeField("OccurredAt", "occurred_at"),
	"provider_id":         metadata.NullableStringField("ProviderID", "provider_id"),
	"provider_event_id":   metadata.NullableStringField("ProviderEventID", "provider_event_id"),
	"provider_message_id": metadata.NullableStringField("ProviderMessageID", "provider_message_id"),
})
