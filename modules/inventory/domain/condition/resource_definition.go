package condition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "conditions"

var ResourceDefinition = metadata.BaseResource("Condition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"code":             metadata.StringField("Code", "code", ""),
	"name":             metadata.StringField("Name", "name", ""),
	"sellable":         metadata.BoolField("Sellable", "sellable", "true"),
	"recoverable":      metadata.BoolField("Recoverable", "recoverable", "true"),
	"valuation_factor": metadata.NumericField("ValuationFactor", "valuation_factor", false),
	"status":           metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", true),
})
