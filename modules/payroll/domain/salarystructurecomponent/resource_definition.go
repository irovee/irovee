package salarystructurecomponent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "salary_structure_components"

var ResourceDefinition = metadata.BaseResource("SalaryStructureComponent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"calculation_order":   metadata.IntField("CalculationOrder", "calculation_order", ""),
	"default_amount":      metadata.NumericField("DefaultAmount", "default_amount", true),
	"default_percentage":  metadata.NumericField("DefaultPercentage", "default_percentage", true),
	"formula_expression":  metadata.TextField("FormulaExpression", "formula_expression"),
	"maximum_amount":      metadata.NumericField("MaximumAmount", "maximum_amount", true),
	"minimum_amount":      metadata.NumericField("MinimumAmount", "minimum_amount", true),
	"salary_component_id": metadata.TextField("SalaryComponentID", "salary_component_id"),
	"salary_structure_id": metadata.TextField("SalaryStructureID", "salary_structure_id"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
