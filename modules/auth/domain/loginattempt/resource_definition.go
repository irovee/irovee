package loginattempt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "login_attempts"

var ResourceDefinition = metadata.BaseResource("LoginAttempt", TableName, map[string]metadata.FieldDefinition{
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":         metadata.LegacyTenantField(false),
	"email_hash":        metadata.StringField("EmailHash", "email_hash", ""),
	"ip_address":        metadata.NullableStringField("IpAddress", "ip_address"),
	"result":            metadata.StringField("Result", "result", ""),
	"error_code":        metadata.NullableStringField("ErrorCode", "error_code"),
	"window_started_at": metadata.NullableTimeField("WindowStartedAt", "window_started_at"),
	"failed_count":      metadata.IntField("FailedCount", "failed_count", "0"),
	"locked_until":      metadata.NullableTimeField("LockedUntil", "locked_until"),
})
