package principalrolescopeassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "principal_role_scope_assignments"

var ResourceDefinition = metadata.BaseResource("PrincipalRoleScopeAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"app_id":                metadata.UUIDField("AppID", "app_id", false),
	"authorization_version": metadata.BigIntField("AuthorizationVersion", "authorization_version", false),
	"include_descendants":   metadata.BoolField("IncludeDescendants", "include_descendants", "false"),
	"principal_id":          metadata.UUIDField("PrincipalID", "principal_id", false),
	"principal_type":        metadata.StringField("PrincipalType", "principal_type", ""),
	"reason":                metadata.TextField("Reason", "reason"),
	"role_id":               metadata.UUIDField("RoleID", "role_id", false),
	"scope_node_id":         metadata.UUIDField("ScopeNodeID", "scope_node_id", false),
	"status":                metadata.StringField("Status", "status", ""),
	"valid_from":            metadata.NullableTimeField("ValidFrom", "valid_from"),
	"valid_until":           metadata.NullableTimeField("ValidUntil", "valid_until"),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"scope_type":            metadata.StringField("ScopeType", "scope_type", ""),
	"effect":                metadata.StringField("Effect", "effect", ""),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
})
