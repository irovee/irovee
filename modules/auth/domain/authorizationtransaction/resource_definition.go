package authorizationtransaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "authorization_transactions"

var ResourceDefinition = metadata.BaseResource("AuthorizationTransaction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(true),
	"account_id":     metadata.UUIDField("AccountID", "account_id", false),
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"code_challenge": metadata.StringField("CodeChallenge", "code_challenge", ""),
	"consumed_at":    metadata.NullableTimeField("ConsumedAt", "consumed_at"),
	"expires_at":     metadata.TimeField("ExpiresAt", "expires_at"),
	"membership_id":  metadata.UUIDField("MembershipID", "membership_id", false),
	"realm_id":       metadata.UUIDField("RealmID", "realm_id", false),
	"redirect_uri":   metadata.TextField("RedirectUri", "redirect_uri"),
	"reference_hash": metadata.StringField("ReferenceHash", "reference_hash", ""),
	"request_digest": metadata.StringField("RequestDigest", "request_digest", ""),
	"session_hash":   metadata.StringField("SessionHash", "session_hash", ""),
	"status":         metadata.EnumField("Status", "status", []string{"pending", "consumed", "expired", "revoked"}),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
