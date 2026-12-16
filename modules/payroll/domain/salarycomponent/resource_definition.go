package salarycomponent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "salary_components"

var ResourceDefinition = metadata.BaseResource("SalaryComponent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"calculation_type_id": metadata.TextField("CalculationTypeID", "calculation_type_id"),
	"code":                metadata.StringField("Code", "code", ""),
	"component_type_id":   metadata.TextField("ComponentTypeID", "component_type_id"),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"formula_expression":  metadata.TextField("FormulaExpression", "formula_expression"),
	"is_prorated":         metadata.BoolField("IsProrated", "is_prorated", "true"),
	"is_recurring":        metadata.BoolField("IsRecurring", "is_recurring", "true"),
	"is_statutory":        metadata.BoolField("IsStatutory", "is_statutory", "false"),
	"name":                metadata.StringField("Name", "name", ""),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "active", "inactive"}),
	"taxability_type_id":  metadata.TextField("TaxabilityTypeID", "taxability_type_id"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
