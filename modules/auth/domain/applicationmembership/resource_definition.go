package applicationmembership

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "application_memberships"

var ResourceDefinition = metadata.BaseResource("ApplicationMembership", TableName, map[string]metadata.FieldDefinition{
	"application_id":     metadata.UUIDField("ApplicationID", "application_id", false),
	"account_id":         metadata.UUIDField("AccountID", "account_id", false),
	"status":             metadata.StringField("Status", "status", ""),
	"membership_version": metadata.IntField("MembershipVersion", "membership_version", "1"),
	"invited_at":         metadata.NullableTimeField("InvitedAt", "invited_at"),
	"accepted_at":        metadata.NullableTimeField("AcceptedAt", "accepted_at"),
	"suspended_at":       metadata.NullableTimeField("SuspendedAt", "suspended_at"),
	"revoked_at":         metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"expires_at":         metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
