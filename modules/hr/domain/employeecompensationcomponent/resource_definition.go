package employeecompensationcomponent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_compensation_components"

var ResourceDefinition = metadata.BaseResource("EmployeeCompensationComponent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"amount":                   metadata.NumericField("Amount", "amount", true),
	"amount_frequency":         metadata.EnumField("AmountFrequency", "amount_frequency", []string{"ANNUAL", "MONTHLY", "WEEKLY", "DAILY", "PAY_PERIOD"}),
	"annualized_amount":        metadata.NumericField("AnnualizedAmount", "annualized_amount", false),
	"effective_from":           metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":             metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_compensation_id": metadata.UUIDField("EmployeeCompensationID", "employee_compensation_id", false),
	"formula_expression":       metadata.TextField("FormulaExpression", "formula_expression"),
	"percentage":               metadata.NumericField("Percentage", "percentage", true),
	"salary_component_id":      metadata.UUIDField("SalaryComponentID", "salary_component_id", false),
	"value_mode":               metadata.EnumField("ValueMode", "value_mode", []string{"FIXED_AMOUNT", "PERCENTAGE", "FORMULA"}),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
