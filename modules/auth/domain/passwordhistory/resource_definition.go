package passwordhistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "password_history"

var ResourceDefinition = metadata.BaseResource("PasswordHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"user_id":       metadata.UUIDField("UserID", "user_id", false),
	"password_hash": metadata.StringField("PasswordHash", "password_hash", ""),
	"algorithm":     metadata.StringField("Algorithm", "algorithm", ""),
	"expires_at":    metadata.NullableTimeField("ExpiresAt", "expires_at"),
})
