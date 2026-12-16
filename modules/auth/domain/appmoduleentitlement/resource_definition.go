package appmoduleentitlement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_module_entitlements"

var ResourceDefinition = metadata.BaseResource("AppModuleEntitlement", TableName, map[string]metadata.FieldDefinition{
	"app_id":      metadata.UUIDField("AppID", "app_id", false),
	"module_key":  metadata.TextField("ModuleKey", "module_key"),
	"status":      metadata.TextField("Status", "status"),
	"enabled_at":  metadata.NullableTimeField("EnabledAt", "enabled_at"),
	"disabled_at": metadata.NullableTimeField("DisabledAt", "disabled_at"),
	"updated_by":  metadata.TextField("UpdatedBy", "updated_by"),
})
