package authorizationcode

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "authorization_codes"

var ResourceDefinition = metadata.BaseResource("AuthorizationCode", TableName, map[string]metadata.FieldDefinition{
	"created_by":                metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":                 metadata.LegacyTenantField(true),
	"client_id":                 metadata.UUIDField("ClientID", "client_id", false),
	"code_hash":                 metadata.StringField("CodeHash", "code_hash", ""),
	"redirect_uri":              metadata.TextField("RedirectUri", "redirect_uri"),
	"scope":                     metadata.TextField("Scope", "scope"),
	"nonce":                     metadata.NullableStringField("Nonce", "nonce"),
	"code_challenge":            metadata.NullableStringField("CodeChallenge", "code_challenge"),
	"code_challenge_method":     metadata.NullableStringField("CodeChallengeMethod", "code_challenge_method"),
	"expires_at":                metadata.TimeField("ExpiresAt", "expires_at"),
	"consumed_at":               metadata.NullableTimeField("ConsumedAt", "consumed_at"),
	"audience":                  metadata.TextField("Audience", "audience"),
	"scope_snapshot":            metadata.JSONField("ScopeSnapshot", "scope_snapshot"),
	"auth_time":                 metadata.NullableTimeField("AuthTime", "auth_time"),
	"acr":                       metadata.NullableStringField("Acr", "acr"),
	"amr":                       metadata.JSONField("Amr", "amr"),
	"realm_id":                  metadata.UUIDField("RealmID", "realm_id", false),
	"application_id":            metadata.UUIDField("ApplicationID", "application_id", false),
	"account_id":                metadata.UUIDField("AccountID", "account_id", false),
	"context_type":              metadata.StringField("ContextType", "context_type", ""),
	"membership_id":             metadata.UUIDField("MembershipID", "membership_id", true),
	"application_membership_id": metadata.UUIDField("ApplicationMembershipID", "application_membership_id", true),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
