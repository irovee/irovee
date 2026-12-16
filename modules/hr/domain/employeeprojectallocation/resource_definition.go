package employeeprojectallocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_project_allocations"

var ResourceDefinition = metadata.BaseResource("EmployeeProjectAllocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"allocation_percentage":  metadata.NumericField("AllocationPercentage", "allocation_percentage", true),
	"billing_type_id":        metadata.UUIDField("BillingTypeID", "billing_type_id", true),
	"effective_from":         metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_assignment_id": metadata.UUIDField("EmployeeAssignmentID", "employee_assignment_id", true),
	"is_primary":             metadata.BoolField("IsPrimary", "is_primary", "false"),
	"project_id":             metadata.UUIDField("ProjectID", "project_id", true),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
