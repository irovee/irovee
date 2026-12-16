package passwordresettoken

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "password_reset_tokens"

var ResourceDefinition = metadata.BaseResource("PasswordResetToken", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"realm_id":       metadata.UUIDField("RealmID", "realm_id", false),
	"account_id":     metadata.UUIDField("AccountID", "account_id", false),
	"email":          metadata.StringField("Email", "email", ""),
	"token_hash":     metadata.StringField("TokenHash", "token_hash", ""),
	"status":         metadata.StringField("Status", "status", ""),
	"expires_at":     metadata.TimeField("ExpiresAt", "expires_at"),
	"consumed_at":    metadata.NullableTimeField("ConsumedAt", "consumed_at"),
	"attempt_count":  metadata.IntField("AttemptCount", "attempt_count", "0"),
	"metadata_json":  metadata.TextField("MetadataJson", "metadata_json"),
})
