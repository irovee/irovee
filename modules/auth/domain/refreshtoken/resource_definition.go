package refreshtoken

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "refresh_tokens"

var ResourceDefinition = metadata.BaseResource("RefreshToken", TableName, map[string]metadata.FieldDefinition{
	"created_by":                   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                   metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":                    metadata.LegacyTenantField(true),
	"client_id":                    metadata.UUIDField("ClientID", "client_id", false),
	"token_hash":                   metadata.StringField("TokenHash", "token_hash", ""),
	"scope":                        metadata.TextField("Scope", "scope"),
	"expires_at":                   metadata.TimeField("ExpiresAt", "expires_at"),
	"revoked_at":                   metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"audience":                     metadata.TextField("Audience", "audience"),
	"subject_type":                 metadata.StringField("SubjectType", "subject_type", ""),
	"subject_id":                   metadata.UUIDField("SubjectID", "subject_id", true),
	"session_id":                   metadata.UUIDField("SessionID", "session_id", true),
	"refresh_family_id":            metadata.UUIDField("RefreshFamilyID", "refresh_family_id", false),
	"status":                       metadata.EnumField("Status", "status", []string{"active", "consumed", "revoked", "expired"}),
	"mfa_level":                    metadata.NullableStringField("MfaLevel", "mfa_level"),
	"issued_at":                    metadata.TimeField("IssuedAt", "issued_at"),
	"consumed_at":                  metadata.NullableTimeField("ConsumedAt", "consumed_at"),
	"reuse_detected_at":            metadata.NullableTimeField("ReuseDetectedAt", "reuse_detected_at"),
	"replaced_by_token_id":         metadata.UUIDField("ReplacedByTokenID", "replaced_by_token_id", true),
	"parent_token_id":              metadata.UUIDField("ParentTokenID", "parent_token_id", true),
	"generation":                   metadata.IntField("Generation", "generation", "0"),
	"absolute_expires_at":          metadata.NullableTimeField("AbsoluteExpiresAt", "absolute_expires_at"),
	"idle_expires_at":              metadata.NullableTimeField("IdleExpiresAt", "idle_expires_at"),
	"last_used_at":                 metadata.NullableTimeField("LastUsedAt", "last_used_at"),
	"last_used_ip_hash":            metadata.NullableStringField("LastUsedIpHash", "last_used_ip_hash"),
	"sender_constraint_type":       metadata.NullableStringField("SenderConstraintType", "sender_constraint_type"),
	"sender_constraint_value_hash": metadata.NullableStringField("SenderConstraintValueHash", "sender_constraint_value_hash"),
	"revocation_reason":            metadata.TextField("RevocationReason", "revocation_reason"),
	"application_membership_id":    metadata.UUIDField("ApplicationMembershipID", "application_membership_id", true),
	"account_id":                   metadata.UUIDField("AccountID", "account_id", false),
	"application_id":               metadata.UUIDField("ApplicationID", "application_id", false),
	"assurance_level":              metadata.StringField("AssuranceLevel", "assurance_level", ""),
	"authorization_version":        metadata.IntField("AuthorizationVersion", "authorization_version", ""),
	"context_type":                 metadata.EnumField("ContextType", "context_type", []string{"app", "tenant", "partner", "platform", "delegated_partner", "delegated_tenant", "emergency"}),
	"membership_id":                metadata.UUIDField("MembershipID", "membership_id", true),
	"realm_id":                     metadata.UUIDField("RealmID", "realm_id", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
