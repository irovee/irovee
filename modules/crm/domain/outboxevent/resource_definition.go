package outboxevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "outbox_events"

var ResourceDefinition = metadata.BaseResource("OutboxEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"attempts":                metadata.IntField("Attempts", "attempts", "0"),
	"available_at":            metadata.TimeField("AvailableAt", "available_at"),
	"causation_id":            metadata.NullableStringField("CausationID", "causation_id"),
	"correlation_id":          metadata.NullableStringField("CorrelationID", "correlation_id"),
	"dedupe_key":              metadata.StringField("DedupeKey", "dedupe_key", ""),
	"event_type":              metadata.StringField("EventType", "event_type", ""),
	"last_error":              metadata.TextField("LastError", "last_error"),
	"payload_json":            metadata.JSONField("PayloadJson", "payload_json"),
	"published_at":            metadata.NullableTimeField("PublishedAt", "published_at"),
	"status":                  metadata.EnumField("Status", "status", []string{"pending", "processing", "published", "failed", "dead_letter"}),
	"subject_id":              metadata.StringField("SubjectID", "subject_id", ""),
	"subject_type":            metadata.StringField("SubjectType", "subject_type", ""),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"automation_attempts":     metadata.IntField("AutomationAttempts", "automation_attempts", "0"),
	"automation_error":        metadata.TextField("AutomationError", "automation_error"),
	"automation_processed_at": metadata.NullableTimeField("AutomationProcessedAt", "automation_processed_at"),
	"automation_status":       metadata.EnumField("AutomationStatus", "automation_status", []string{"pending", "processing", "completed", "failed", "dead_letter"}),
	"created_by":              metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":              metadata.StringField("UpdatedBy", "updated_by", ""),
})
