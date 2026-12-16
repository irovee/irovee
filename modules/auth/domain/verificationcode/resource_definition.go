package verificationcode

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "verification_codes"

var ResourceDefinition = metadata.BaseResource("VerificationCode", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"realm_id":       metadata.UUIDField("RealmID", "realm_id", false),
	"account_id":     metadata.UUIDField("AccountID", "account_id", false),
	"identifier_id":  metadata.UUIDField("IdentifierID", "identifier_id", false),
	"channel":        metadata.EnumField("Channel", "channel", []string{"email"}),
	"destination":    metadata.StringField("Destination", "destination", ""),
	"purpose":        metadata.EnumField("Purpose", "purpose", []string{"signup_admin"}),
	"code_hash":      metadata.StringField("CodeHash", "code_hash", ""),
	"expires_at":     metadata.TimeField("ExpiresAt", "expires_at"),
	"consumed_at":    metadata.NullableTimeField("ConsumedAt", "consumed_at"),
	"metadata":       metadata.JSONField("Metadata", "metadata"),
	"status":         metadata.EnumField("Status", "status", []string{"active", "consumed", "invalidated", "expired"}),
	"attempt_count":  metadata.IntField("AttemptCount", "attempt_count", "0"),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
