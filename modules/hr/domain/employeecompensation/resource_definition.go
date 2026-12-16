package employeecompensation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_compensations"

var ResourceDefinition = metadata.BaseResource("EmployeeCompensation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"annual_ctc":              metadata.NumericField("AnnualCtc", "annual_ctc", false),
	"annual_fixed":            metadata.NumericField("AnnualFixed", "annual_fixed", false),
	"annual_variable_target":  metadata.NumericField("AnnualVariableTarget", "annual_variable_target", false),
	"approval_transaction_id": metadata.UUIDField("ApprovalTransactionID", "approval_transaction_id", true),
	"change_reason_id":        metadata.UUIDField("ChangeReasonID", "change_reason_id", true),
	"currency_id":             metadata.UUIDField("CurrencyID", "currency_id", false),
	"effective_from":          metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":            metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_assignment_id":  metadata.UUIDField("EmployeeAssignmentID", "employee_assignment_id", false),
	"employment_id":           metadata.UUIDField("EmploymentID", "employment_id", false),
	"pay_frequency_id":        metadata.UUIDField("PayFrequencyID", "pay_frequency_id", false),
	"pay_group_id":            metadata.UUIDField("PayGroupID", "pay_group_id", false),
	"salary_structure_id":     metadata.UUIDField("SalaryStructureID", "salary_structure_id", false),
	"status":                  metadata.EnumField("Status", "status", []string{"DRAFT", "PENDING_APPROVAL", "APPROVED", "ACTIVE", "SUPERSEDED", "CANCELLED"}),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
