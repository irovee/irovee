package appworkspace

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_workspaces"

var ResourceDefinition = metadata.BaseResource("AppWorkspace", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
})
