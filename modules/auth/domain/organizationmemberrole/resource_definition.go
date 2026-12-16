package organizationmemberrole

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "organization_member_roles"

var ResourceDefinition = metadata.BaseResource("OrganizationMemberRole", TableName, map[string]metadata.FieldDefinition{
	"organization_member_id": metadata.UUIDField("OrganizationMemberID", "organization_member_id", false),
	"role_id":                metadata.UUIDField("RoleID", "role_id", false),
	"tenant_id":              metadata.LegacyTenantField(false),
	"created_by":             metadata.NullableStringField("CreatedBy", "created_by"),
})
