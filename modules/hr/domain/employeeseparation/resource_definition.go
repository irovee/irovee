package employeeseparation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_separations"

var ResourceDefinition = metadata.BaseResource("EmployeeSeparation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"actual_last_working_date":    metadata.NullableTimeField("ActualLastWorkingDate", "actual_last_working_date"),
	"approved_at":                 metadata.NullableTimeField("ApprovedAt", "approved_at"),
	"approved_by":                 metadata.UUIDField("ApprovedBy", "approved_by", true),
	"approved_last_working_date":  metadata.NullableTimeField("ApprovedLastWorkingDate", "approved_last_working_date"),
	"cancellation_reason":         metadata.TextField("CancellationReason", "cancellation_reason"),
	"comments":                    metadata.TextField("Comments", "comments"),
	"eligible_for_rehire_after":   metadata.NullableTimeField("EligibleForRehireAfter", "eligible_for_rehire_after"),
	"employee_reported_reason_id": metadata.UUIDField("EmployeeReportedReasonID", "employee_reported_reason_id", true),
	"employment_id":               metadata.UUIDField("EmploymentID", "employment_id", false),
	"hr_confirmed_reason_id":      metadata.UUIDField("HrConfirmedReasonID", "hr_confirmed_reason_id", true),
	"initiated_by":                metadata.UUIDField("InitiatedBy", "initiated_by", true),
	"notice_calculation_snapshot": metadata.JSONField("NoticeCalculationSnapshot", "notice_calculation_snapshot"),
	"notice_period_days":          metadata.NullableIntField("NoticePeriodDays", "notice_period_days"),
	"notice_period_waived_days":   metadata.NullableIntField("NoticePeriodWaivedDays", "notice_period_waived_days"),
	"notice_recovery_days":        metadata.NullableIntField("NoticeRecoveryDays", "notice_recovery_days"),
	"rehire_eligibility_id":       metadata.UUIDField("RehireEligibilityID", "rehire_eligibility_id", true),
	"requested_last_working_date": metadata.NullableTimeField("RequestedLastWorkingDate", "requested_last_working_date"),
	"resignation_submitted_date":  metadata.NullableTimeField("ResignationSubmittedDate", "resignation_submitted_date"),
	"separation_policy_snapshot":  metadata.JSONField("SeparationPolicySnapshot", "separation_policy_snapshot"),
	"separation_type_id":          metadata.UUIDField("SeparationTypeID", "separation_type_id", false),
	"status":                      metadata.EnumField("Status", "status", []string{"DRAFT", "PENDING_APPROVAL", "APPROVED", "REJECTED", "CLEARANCE_IN_PROGRESS", "COMPLETED", "WITHDRAWN", "CANCELLED", "WORKFLOW_FAILED"}),
	"version":                     metadata.BigIntField("Version", "version", false),
	"withdrawn_at":                metadata.NullableTimeField("WithdrawnAt", "withdrawn_at"),
	"withdrawn_by":                metadata.UUIDField("WithdrawnBy", "withdrawn_by", true),
	"workflow_instance_id":        metadata.UUIDField("WorkflowInstanceID", "workflow_instance_id", true),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
