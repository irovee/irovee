package refreshfamily

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "refresh_families"

var ResourceDefinition = metadata.BaseResource("RefreshFamily", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(true),
	"account_id":                metadata.UUIDField("AccountID", "account_id", false),
	"application_id":            metadata.UUIDField("ApplicationID", "application_id", false),
	"audience":                  metadata.StringField("Audience", "audience", ""),
	"authorization_version":     metadata.IntField("AuthorizationVersion", "authorization_version", ""),
	"client_id":                 metadata.UUIDField("ClientID", "client_id", false),
	"context_type":              metadata.EnumField("ContextType", "context_type", []string{"app", "tenant", "partner", "platform", "delegated_partner", "delegated_tenant", "emergency"}),
	"expires_at":                metadata.TimeField("ExpiresAt", "expires_at"),
	"membership_id":             metadata.UUIDField("MembershipID", "membership_id", true),
	"application_membership_id": metadata.UUIDField("ApplicationMembershipID", "application_membership_id", true),
	"realm_id":                  metadata.UUIDField("RealmID", "realm_id", false),
	"reuse_detected_at":         metadata.NullableTimeField("ReuseDetectedAt", "reuse_detected_at"),
	"revoked_at":                metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"scope":                     metadata.TextField("Scope", "scope"),
	"status":                    metadata.EnumField("Status", "status", []string{"active", "revoked", "expired", "compromised"}),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
