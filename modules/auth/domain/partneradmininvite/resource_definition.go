package partneradmininvite

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_admin_invites"

var ResourceDefinition = metadata.BaseResource("PartnerAdminInvite", TableName, map[string]metadata.FieldDefinition{
	"email":          metadata.StringField("Email", "email", ""),
	"role":           metadata.StringField("Role", "role", ""),
	"token_hash":     metadata.StringField("TokenHash", "token_hash", ""),
	"status":         metadata.StringField("Status", "status", ""),
	"invited_by":     metadata.StringField("InvitedBy", "invited_by", ""),
	"accepted_by":    metadata.NullableStringField("AcceptedBy", "accepted_by"),
	"expires_at":     metadata.TimeField("ExpiresAt", "expires_at"),
	"accepted_at":    metadata.NullableTimeField("AcceptedAt", "accepted_at"),
	"revoked_at":     metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"revoked_by":     metadata.NullableStringField("RevokedBy", "revoked_by"),
	"revoked_reason": metadata.TextField("RevokedReason", "revoked_reason"),
})
