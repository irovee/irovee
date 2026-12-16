package activityattempt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "activity_attempts"

var ResourceDefinition = metadata.BaseResource("ActivityAttempt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"instance_id":       metadata.StringField("InstanceID", "instance_id", ""),
	"activity_id":       metadata.UUIDField("ActivityID", "activity_id", false),
	"activation_number": metadata.IntField("ActivationNumber", "activation_number", ""),
	"attempt_number":    metadata.IntField("AttemptNumber", "attempt_number", ""),
	"fencing_token":     metadata.BigIntField("FencingToken", "fencing_token", false),
	"status":            metadata.EnumField("Status", "status", []string{"started", "succeeded", "failed", "cancelled"}),
	"input_digest":      metadata.StringField("InputDigest", "input_digest", ""),
	"result_digest":     metadata.NullableStringField("ResultDigest", "result_digest"),
	"error_code":        metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":     metadata.TextField("ErrorMessage", "error_message"),
	"recorded_at":       metadata.TimeField("RecordedAt", "recorded_at"),
})
