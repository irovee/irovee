package casetype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "case_types"

var ResourceDefinition = metadata.BaseResource("CaseType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"code":                  metadata.StringField("Code", "code", ""),
	"name":                  metadata.StringField("Name", "name", ""),
	"default_priority":      metadata.StringField("DefaultPriority", "default_priority", ""),
	"default_sla_policy_id": metadata.UUIDField("DefaultSlaPolicyID", "default_sla_policy_id", true),
	"status":                metadata.StringField("Status", "status", ""),
	"version":               metadata.BigIntField("Version", "version", false),
})
