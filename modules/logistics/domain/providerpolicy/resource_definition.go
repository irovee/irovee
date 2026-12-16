package providerpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "provider_policies"

var ResourceDefinition = metadata.BaseResource("ProviderPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"capability":            metadata.StringField("Capability", "capability", ""),
	"provider_account_code": metadata.StringField("ProviderAccountCode", "provider_account_code", ""),
	"status":                metadata.EnumField("Status", "status", []string{"active", "inactive"}),
})
