package session

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sessions"

var ResourceDefinition = metadata.BaseResource("Session", TableName, map[string]metadata.FieldDefinition{
	"created_by":                metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":                 metadata.LegacyTenantField(true),
	"user_id":                   metadata.UUIDField("UserID", "user_id", true),
	"client_id":                 metadata.UUIDField("ClientID", "client_id", true),
	"ip_address":                metadata.NullableStringField("IpAddress", "ip_address"),
	"user_agent":                metadata.TextField("UserAgent", "user_agent"),
	"expires_at":                metadata.TimeField("ExpiresAt", "expires_at"),
	"revoked_at":                metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"session_hash":              metadata.StringField("SessionHash", "session_hash", ""),
	"mfa_level":                 metadata.NullableStringField("MfaLevel", "mfa_level"),
	"mfa_verified_at":           metadata.NullableTimeField("MfaVerifiedAt", "mfa_verified_at"),
	"revoked_reason":            metadata.TextField("RevokedReason", "revoked_reason"),
	"connection_id":             metadata.UUIDField("ConnectionID", "connection_id", true),
	"organization_id":           metadata.UUIDField("OrganizationID", "organization_id", true),
	"authentication_time":       metadata.NullableTimeField("AuthenticationTime", "authentication_time"),
	"last_activity_at":          metadata.NullableTimeField("LastActivityAt", "last_activity_at"),
	"idle_expires_at":           metadata.NullableTimeField("IdleExpiresAt", "idle_expires_at"),
	"absolute_expires_at":       metadata.NullableTimeField("AbsoluteExpiresAt", "absolute_expires_at"),
	"acr":                       metadata.NullableStringField("Acr", "acr"),
	"amr":                       metadata.JSONField("Amr", "amr"),
	"ip_hash":                   metadata.NullableStringField("IpHash", "ip_hash"),
	"user_agent_hash":           metadata.NullableStringField("UserAgentHash", "user_agent_hash"),
	"credentials_version":       metadata.BigIntField("CredentialsVersion", "credentials_version", false),
	"application_membership_id": metadata.UUIDField("ApplicationMembershipID", "application_membership_id", true),
	"account_id":                metadata.UUIDField("AccountID", "account_id", false),
	"application_id":            metadata.UUIDField("ApplicationID", "application_id", false),
	"assurance_level":           metadata.StringField("AssuranceLevel", "assurance_level", ""),
	"auth_methods":              metadata.JSONField("AuthMethods", "auth_methods"),
	"auth_time":                 metadata.TimeField("AuthTime", "auth_time"),
	"context_type":              metadata.EnumField("ContextType", "context_type", []string{"app", "tenant", "partner", "platform", "delegated_partner", "delegated_tenant", "emergency"}),
	"last_seen_at":              metadata.TimeField("LastSeenAt", "last_seen_at"),
	"membership_id":             metadata.UUIDField("MembershipID", "membership_id", true),
	"realm_id":                  metadata.UUIDField("RealmID", "realm_id", false),
	"status":                    metadata.EnumField("Status", "status", []string{"active", "expired", "revoked"}),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
