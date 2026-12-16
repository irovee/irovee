package appcustompermissiondefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_custom_permission_definitions"

var ResourceDefinition = metadata.BaseResource("AppCustomPermissionDefinition", TableName, map[string]metadata.FieldDefinition{
	"app_id":     metadata.UUIDField("AppID", "app_id", false),
	"permission": metadata.TextField("Permission", "permission"),
	"created_by": metadata.TextField("CreatedBy", "created_by"),
	"updated_by": metadata.TextField("UpdatedBy", "updated_by"),
})
