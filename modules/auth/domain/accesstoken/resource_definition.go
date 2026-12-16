package accesstoken

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "access_tokens"

var ResourceDefinition = metadata.BaseResource("AccessToken", TableName, map[string]metadata.FieldDefinition{
	"created_by":                metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":                 metadata.LegacyTenantField(true),
	"client_id":                 metadata.UUIDField("ClientID", "client_id", false),
	"token_hash":                metadata.StringField("TokenHash", "token_hash", ""),
	"scope":                     metadata.TextField("Scope", "scope"),
	"expires_at":                metadata.TimeField("ExpiresAt", "expires_at"),
	"revoked_at":                metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"audience":                  metadata.TextField("Audience", "audience"),
	"jti":                       metadata.NullableStringField("Jti", "jti"),
	"realm_id":                  metadata.UUIDField("RealmID", "realm_id", false),
	"application_id":            metadata.UUIDField("ApplicationID", "application_id", false),
	"account_id":                metadata.UUIDField("AccountID", "account_id", true),
	"context_type":              metadata.StringField("ContextType", "context_type", ""),
	"membership_id":             metadata.UUIDField("MembershipID", "membership_id", true),
	"application_membership_id": metadata.UUIDField("ApplicationMembershipID", "application_membership_id", true),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
