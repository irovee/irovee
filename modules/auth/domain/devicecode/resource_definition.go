package devicecode

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "device_codes"

var ResourceDefinition = metadata.BaseResource("DeviceCode", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":      metadata.LegacyTenantField(false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"device_hash":    metadata.StringField("DeviceHash", "device_hash", ""),
	"user_code":      metadata.StringField("UserCode", "user_code", ""),
	"scope":          metadata.TextField("Scope", "scope"),
	"interval_sec":   metadata.IntField("IntervalSec", "interval_sec", "5"),
	"expires_at":     metadata.TimeField("ExpiresAt", "expires_at"),
	"approved_at":    metadata.NullableTimeField("ApprovedAt", "approved_at"),
	"user_id":        metadata.UUIDField("UserID", "user_id", true),
	"last_polled_at": metadata.NullableTimeField("LastPolledAt", "last_polled_at"),
	"audience":       metadata.TextField("Audience", "audience"),
	"status":         metadata.StringField("Status", "status", ""),
	"denied_at":      metadata.NullableTimeField("DeniedAt", "denied_at"),
})
