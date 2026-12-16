package modulepermissiondefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "module_permission_definitions"

var ResourceDefinition = metadata.BaseResource("ModulePermissionDefinition", TableName, map[string]metadata.FieldDefinition{
	"module_key": metadata.TextField("ModuleKey", "module_key"),
	"permission": metadata.TextField("Permission", "permission"),
	"status":     metadata.TextField("Status", "status"),
})
