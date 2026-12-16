package rolepermissiongrant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "role_permission_grants"

var ResourceDefinition = metadata.BaseResource("RolePermissionGrant", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"grant_pattern": metadata.StringField("GrantPattern", "grant_pattern", ""),
	"role_id":       metadata.UUIDField("RoleID", "role_id", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
