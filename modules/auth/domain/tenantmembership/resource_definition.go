package tenantmembership

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_memberships"

var ResourceDefinition = metadata.BaseResource("TenantMembership", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"accepted_at":        metadata.NullableTimeField("AcceptedAt", "accepted_at"),
	"account_id":         metadata.UUIDField("AccountID", "account_id", false),
	"expires_at":         metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"invited_at":         metadata.NullableTimeField("InvitedAt", "invited_at"),
	"membership_version": metadata.IntField("MembershipVersion", "membership_version", "1"),
	"revoked_at":         metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"status":             metadata.EnumField("Status", "status", []string{"invited", "active", "suspended", "revoked", "expired", "pending_transfer"}),
	"suspended_at":       metadata.NullableTimeField("SuspendedAt", "suspended_at"),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
