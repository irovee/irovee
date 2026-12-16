package variablepayplan

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "variable_pay_plans"

var ResourceDefinition = metadata.BaseResource("VariablePayPlan", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"calculation_rules_json": metadata.JSONField("CalculationRulesJson", "calculation_rules_json"),
	"code":                   metadata.StringField("Code", "code", ""),
	"currency_id":            metadata.UUIDField("CurrencyID", "currency_id", false),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"name":                   metadata.StringField("Name", "name", ""),
	"status":                 metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"target_percentage":      metadata.NumericField("TargetPercentage", "target_percentage", true),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
