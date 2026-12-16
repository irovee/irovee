package organizationinvitation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "organization_invitations"

var ResourceDefinition = metadata.BaseResource("OrganizationInvitation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"organization_id":          metadata.UUIDField("OrganizationID", "organization_id", false),
	"inviter_user_id":          metadata.UUIDField("InviterUserID", "inviter_user_id", true),
	"invitee_email_normalized": metadata.StringField("InviteeEmailNormalized", "invitee_email_normalized", ""),
	"connection_id":            metadata.UUIDField("ConnectionID", "connection_id", true),
	"token_hash":               metadata.StringField("TokenHash", "token_hash", ""),
	"status":                   metadata.StringField("Status", "status", ""),
	"expires_at":               metadata.TimeField("ExpiresAt", "expires_at"),
	"accepted_at":              metadata.NullableTimeField("AcceptedAt", "accepted_at"),
	"accepted_by_user_id":      metadata.UUIDField("AcceptedByUserID", "accepted_by_user_id", true),
	"revoked_at":               metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"created_by":               metadata.NullableStringField("CreatedBy", "created_by"),
})
