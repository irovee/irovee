package allocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allocations"

var ResourceDefinition = metadata.BaseResource("Allocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"report_line_id":    metadata.UUIDField("ReportLineID", "report_line_id", false),
	"allocation_number": metadata.IntField("AllocationNumber", "allocation_number", ""),
	"dimension_type":    metadata.StringField("DimensionType", "dimension_type", ""),
	"dimension_ref":     metadata.StringField("DimensionRef", "dimension_ref", ""),
	"percentage":        metadata.NumericField("Percentage", "percentage", true),
	"amount":            metadata.NumericField("Amount", "amount", false),
	"currency_code":     metadata.StringField("CurrencyCode", "currency_code", ""),
	"status":            metadata.EnumField("Status", "status", []string{"active", "replaced", "cancelled"}),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":    metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":    metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
