package groupmembership

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "group_memberships"

var ResourceDefinition = metadata.BaseResource("GroupMembership", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"expires_at":    metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"group_id":      metadata.UUIDField("GroupID", "group_id", false),
	"membership_id": metadata.UUIDField("MembershipID", "membership_id", false),
	"status":        metadata.EnumField("Status", "status", []string{"active", "revoked"}),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
