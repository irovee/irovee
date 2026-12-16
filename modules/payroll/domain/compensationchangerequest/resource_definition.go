package compensationchangerequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "compensation_change_requests"

var ResourceDefinition = metadata.BaseResource("CompensationChangeRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"approval_transaction_id":    metadata.UUIDField("ApprovalTransactionID", "approval_transaction_id", true),
	"change_reason_id":           metadata.UUIDField("ChangeReasonID", "change_reason_id", true),
	"employee_assignment_id":     metadata.UUIDField("EmployeeAssignmentID", "employee_assignment_id", false),
	"employment_id":              metadata.UUIDField("EmploymentID", "employment_id", false),
	"proposed_compensation_json": metadata.JSONField("ProposedCompensationJson", "proposed_compensation_json"),
	"proposed_effective_date":    metadata.TimeField("ProposedEffectiveDate", "proposed_effective_date"),
	"status":                     metadata.EnumField("Status", "status", []string{"DRAFT", "PENDING_APPROVAL", "APPROVED", "REJECTED", "APPLIED", "CANCELLED"}),
	"created_by":                 metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                 metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
