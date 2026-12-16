package provider

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "providers"

var ResourceDefinition = metadata.BaseResource("Provider", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"code":         metadata.StringField("Code", "code", ""),
	"display_name": metadata.StringField("DisplayName", "display_name", ""),
	"status":       metadata.StringField("Status", "status", ""),
	"capabilities": metadata.JSONField("Capabilities", "capabilities"),
})
