package membershipinvitation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "membership_invitations"

var ResourceDefinition = metadata.BaseResource("MembershipInvitation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(true),
	"acceptance_host":         metadata.StringField("AcceptanceHost", "acceptance_host", ""),
	"accepted_at":             metadata.NullableTimeField("AcceptedAt", "accepted_at"),
	"accepted_by_account_id":  metadata.UUIDField("AcceptedByAccountID", "accepted_by_account_id", true),
	"application_id":          metadata.UUIDField("ApplicationID", "application_id", true),
	"credential_hash":         metadata.StringField("CredentialHash", "credential_hash", ""),
	"display_value_encrypted": metadata.TextField("DisplayValueEncrypted", "display_value_encrypted"),
	"expires_at":              metadata.TimeField("ExpiresAt", "expires_at"),
	"identifier_hash":         metadata.StringField("IdentifierHash", "identifier_hash", ""),
	"invited_by_account_id":   metadata.UUIDField("InvitedByAccountID", "invited_by_account_id", false),
	"realm_id":                metadata.UUIDField("RealmID", "realm_id", false),
	"reason":                  metadata.TextField("Reason", "reason"),
	"revoked_at":              metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"role_key":                metadata.StringField("RoleKey", "role_key", ""),
	"status":                  metadata.EnumField("Status", "status", []string{"pending", "accepted", "revoked", "expired"}),
	"target_ref":              metadata.StringField("TargetRef", "target_ref", ""),
	"target_type":             metadata.EnumField("TargetType", "target_type", []string{"platform", "application", "partner", "tenant", "organization"}),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
