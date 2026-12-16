package employmenttype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employment_types"

var ResourceDefinition = metadata.BaseResource("EmploymentType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"allow_indefinite_employment": metadata.BoolField("AllowIndefiniteEmployment", "allow_indefinite_employment", "true"),
	"allow_multiple_employments":  metadata.BoolField("AllowMultipleEmployments", "allow_multiple_employments", "false"),
	"code":                        metadata.StringField("Code", "code", ""),
	"default_notice_period_unit":  metadata.NullableStringField("DefaultNoticePeriodUnit", "default_notice_period_unit"),
	"default_notice_period_value": metadata.NullableIntField("DefaultNoticePeriodValue", "default_notice_period_value"),
	"default_probation_days":      metadata.NullableIntField("DefaultProbationDays", "default_probation_days"),
	"description":                 metadata.TextField("Description", "description"),
	"display_order":               metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"eligible_for_benefits":       metadata.BoolField("EligibleForBenefits", "eligible_for_benefits", "true"),
	"eligible_for_bonus":          metadata.BoolField("EligibleForBonus", "eligible_for_bonus", "true"),
	"eligible_for_leave":          metadata.BoolField("EligibleForLeave", "eligible_for_leave", "true"),
	"eligible_for_overtime":       metadata.BoolField("EligibleForOvertime", "eligible_for_overtime", "false"),
	"eligible_for_payroll":        metadata.BoolField("EligibleForPayroll", "eligible_for_payroll", "true"),
	"name":                        metadata.StringField("Name", "name", ""),
	"requires_contract":           metadata.BoolField("RequiresContract", "requires_contract", "false"),
	"requires_contract_end_date":  metadata.BoolField("RequiresContractEndDate", "requires_contract_end_date", "false"),
	"requires_probation":          metadata.BoolField("RequiresProbation", "requires_probation", "false"),
	"status":                      metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"system_category":             metadata.EnumField("SystemCategory", "system_category", []string{"permanent", "fixed_term", "temporary", "probationary", "intern", "trainee", "apprentice", "part_time", "other"}),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
