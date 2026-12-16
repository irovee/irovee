package notificationdelivery

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "notification_deliveries"

var ResourceDefinition = metadata.BaseResource("NotificationDelivery", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"attempt_count":      metadata.IntField("AttemptCount", "attempt_count", "0"),
	"channel":            metadata.EnumField("Channel", "channel", []string{"EMAIL", "SMS", "PUSH", "IN_APP"}),
	"delivered_at":       metadata.NullableTimeField("DeliveredAt", "delivered_at"),
	"intent_id":          metadata.UUIDField("IntentID", "intent_id", false),
	"last_error_code":    metadata.NullableStringField("LastErrorCode", "last_error_code"),
	"last_error_message": metadata.TextField("LastErrorMessage", "last_error_message"),
	"next_attempt_at":    metadata.NullableTimeField("NextAttemptAt", "next_attempt_at"),
	"notification_id":    metadata.UUIDField("NotificationID", "notification_id", true),
	"queued_at":          metadata.NullableTimeField("QueuedAt", "queued_at"),
	"recipient_id":       metadata.UUIDField("RecipientID", "recipient_id", false),
	"school_id":          metadata.UUIDField("SchoolID", "school_id", false),
	"send_job_id":        metadata.UUIDField("SendJobID", "send_job_id", true),
	"status":             metadata.EnumField("Status", "status", []string{"PENDING", "PROCESSING", "QUEUED", "DELIVERED", "SKIPPED", "RETRY", "DEAD_LETTER"}),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
