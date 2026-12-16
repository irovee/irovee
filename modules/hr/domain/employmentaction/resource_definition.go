package employmentaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employment_actions"

var ResourceDefinition = metadata.BaseResource("EmploymentAction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"attempt_count":          metadata.IntField("AttemptCount", "attempt_count", "0"),
	"batch_id":               metadata.UUIDField("BatchID", "batch_id", false),
	"completed_at":           metadata.NullableTimeField("CompletedAt", "completed_at"),
	"employee_assignment_id": metadata.UUIDField("EmployeeAssignmentID", "employee_assignment_id", false),
	"employment_id":          metadata.UUIDField("EmploymentID", "employment_id", false),
	"error_code":             metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":          metadata.TextField("ErrorMessage", "error_message"),
	"result_assignment_id":   metadata.UUIDField("ResultAssignmentID", "result_assignment_id", true),
	"status":                 metadata.EnumField("Status", "status", []string{"DRAFT", "APPROVED", "PROCESSING", "COMPLETED", "FAILED", "CANCELLED"}),
	"version":                metadata.BigIntField("Version", "version", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
