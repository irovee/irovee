package mobilecode

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mobile_codes"

var ResourceDefinition = metadata.BaseResource("MobileCode", TableName, map[string]metadata.FieldDefinition{
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":   metadata.LegacyTenantField(false),
	"client_id":   metadata.UUIDField("ClientID", "client_id", false),
	"user_id":     metadata.UUIDField("UserID", "user_id", true),
	"phone":       metadata.StringField("Phone", "phone", ""),
	"code_hash":   metadata.StringField("CodeHash", "code_hash", ""),
	"expires_at":  metadata.BigIntField("ExpiresAt", "expires_at", true),
	"consumed_at": metadata.BigIntField("ConsumedAt", "consumed_at", true),
	"metadata":    metadata.JSONField("Metadata", "metadata"),
})
