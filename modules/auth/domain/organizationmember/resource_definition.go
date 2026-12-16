package organizationmember

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "organization_members"

var ResourceDefinition = metadata.BaseResource("OrganizationMember", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
	"user_id":         metadata.UUIDField("UserID", "user_id", false),
	"status":          metadata.StringField("Status", "status", ""),
	"joined_at":       metadata.NullableTimeField("JoinedAt", "joined_at"),
	"suspended_at":    metadata.NullableTimeField("SuspendedAt", "suspended_at"),
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
})
