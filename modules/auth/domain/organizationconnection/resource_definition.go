package organizationconnection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "organization_connections"

var ResourceDefinition = metadata.BaseResource("OrganizationConnection", TableName, map[string]metadata.FieldDefinition{
	"organization_id":            metadata.UUIDField("OrganizationID", "organization_id", false),
	"connection_id":              metadata.UUIDField("ConnectionID", "connection_id", false),
	"tenant_id":                  metadata.LegacyTenantField(false),
	"assign_membership_on_login": metadata.BoolField("AssignMembershipOnLogin", "assign_membership_on_login", "false"),
	"is_enabled":                 metadata.BoolField("IsEnabled", "is_enabled", "true"),
	"created_by":                 metadata.NullableStringField("CreatedBy", "created_by"),
})
