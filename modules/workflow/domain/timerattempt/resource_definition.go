package timerattempt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "timer_attempts"

var ResourceDefinition = metadata.BaseResource("TimerAttempt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"instance_id":     metadata.StringField("InstanceID", "instance_id", ""),
	"subscription_id": metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"firing_id":       metadata.UUIDField("FiringID", "firing_id", false),
	"attempt_number":  metadata.IntField("AttemptNumber", "attempt_number", ""),
	"fencing_token":   metadata.BigIntField("FencingToken", "fencing_token", false),
	"scheduled_for":   metadata.TimeField("ScheduledFor", "scheduled_for"),
	"fired_at":        metadata.TimeField("FiredAt", "fired_at"),
	"status":          metadata.EnumField("Status", "status", []string{"started", "succeeded", "failed", "cancelled"}),
	"error_code":      metadata.NullableStringField("ErrorCode", "error_code"),
})
