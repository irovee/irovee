package notificationintent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "notification_intents"

var ResourceDefinition = metadata.BaseResource("NotificationIntent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"event_type":     metadata.StringField("EventType", "event_type", ""),
	"payload_json":   metadata.JSONField("PayloadJson", "payload_json"),
	"recipient_id":   metadata.UUIDField("RecipientID", "recipient_id", false),
	"recipient_type": metadata.StringField("RecipientType", "recipient_type", ""),
	"resource_id":    metadata.UUIDField("ResourceID", "resource_id", false),
	"resource_type":  metadata.StringField("ResourceType", "resource_type", ""),
	"school_id":      metadata.UUIDField("SchoolID", "school_id", false),
	"status":         metadata.EnumField("Status", "status", []string{"PENDING", "PROCESSING", "DISPATCHED", "PARTIAL_FAILURE", "NO_RECIPIENTS", "FAILED"}),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
