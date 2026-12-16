package custommoduleacl

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_module_acls"

var ResourceDefinition = metadata.BaseResource("CustomModuleAcl", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"module_id":    metadata.UUIDField("ModuleID", "module_id", false),
	"role_id":      metadata.UUIDField("RoleID", "role_id", false),
	"capabilities": metadata.JSONField("Capabilities", "capabilities"),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":      metadata.BigIntField("Version", "version", false),
})
