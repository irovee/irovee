package legalholdscope

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "legal_hold_scopes"

var ResourceDefinition = metadata.BaseResource("LegalHoldScope", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"legal_hold_id":   metadata.UUIDField("LegalHoldID", "legal_hold_id", false),
	"module_key":      metadata.TextField("ModuleKey", "module_key"),
	"retention_class": metadata.TextField("RetentionClass", "retention_class"),
	"table_name":      metadata.TextField("TableName", "table_name"),
})
