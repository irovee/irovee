package employmentstatuse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employment_statuses"

var ResourceDefinition = metadata.BaseResource("EmploymentStatuse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"allows_assignment_change":   metadata.BoolField("AllowsAssignmentChange", "allows_assignment_change", "false"),
	"allows_compensation_change": metadata.BoolField("AllowsCompensationChange", "allows_compensation_change", "false"),
	"allows_profile_update":      metadata.BoolField("AllowsProfileUpdate", "allows_profile_update", "false"),
	"code":                       metadata.StringField("Code", "code", ""),
	"description":                metadata.TextField("Description", "description"),
	"display_order":              metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":             metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":               metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_can_login":         metadata.BoolField("EmployeeCanLogin", "employee_can_login", "false"),
	"included_in_attendance":     metadata.BoolField("IncludedInAttendance", "included_in_attendance", "false"),
	"included_in_benefits":       metadata.BoolField("IncludedInBenefits", "included_in_benefits", "false"),
	"included_in_headcount":      metadata.BoolField("IncludedInHeadcount", "included_in_headcount", "false"),
	"included_in_leave":          metadata.BoolField("IncludedInLeave", "included_in_leave", "false"),
	"included_in_payroll":        metadata.BoolField("IncludedInPayroll", "included_in_payroll", "false"),
	"is_active_employment":       metadata.BoolField("IsActiveEmployment", "is_active_employment", "false"),
	"is_initial_status":          metadata.BoolField("IsInitialStatus", "is_initial_status", "false"),
	"is_terminal_status":         metadata.BoolField("IsTerminalStatus", "is_terminal_status", "false"),
	"name":                       metadata.StringField("Name", "name", ""),
	"status":                     metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"system_category":            metadata.EnumField("SystemCategory", "system_category", []string{"pre_hire", "active", "temporarily_inactive", "notice_period", "suspended", "terminated", "retired", "deceased"}),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
