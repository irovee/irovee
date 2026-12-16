package queueitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "queue_items"

var ResourceDefinition = metadata.BaseResource("QueueItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"profile_id":               metadata.StringField("ProfileID", "profile_id", ""),
	"post_id":                  metadata.StringField("PostID", "post_id", ""),
	"schedule_id":              metadata.NullableStringField("ScheduleID", "schedule_id"),
	"position":                 metadata.BigIntField("Position", "position", false),
	"status":                   metadata.StringField("Status", "status", ""),
	"scheduled_at":             metadata.NullableStringField("ScheduledAt", "scheduled_at"),
	"published_at":             metadata.NullableStringField("PublishedAt", "published_at"),
	"external_ref":             metadata.NullableStringField("ExternalRef", "external_ref"),
	"created_by":               metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":               metadata.NullableStringField("UpdatedBy", "updated_by"),
	"locked_by":                metadata.NullableStringField("LockedBy", "locked_by"),
	"locked_at":                metadata.NullableStringField("LockedAt", "locked_at"),
	"lock_expires_at":          metadata.NullableStringField("LockExpiresAt", "lock_expires_at"),
	"attempt_count":            metadata.BigIntField("AttemptCount", "attempt_count", false),
	"max_attempts":             metadata.BigIntField("MaxAttempts", "max_attempts", false),
	"next_retry_at":            metadata.NullableStringField("NextRetryAt", "next_retry_at"),
	"last_attempt_at":          metadata.NullableStringField("LastAttemptAt", "last_attempt_at"),
	"last_error_code":          metadata.NullableStringField("LastErrorCode", "last_error_code"),
	"last_error_message":       metadata.TextField("LastErrorMessage", "last_error_message"),
	"provider_idempotency_key": metadata.NullableStringField("ProviderIdempotencyKey", "provider_idempotency_key"),
})
