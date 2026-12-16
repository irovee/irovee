package day

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "days"

var ResourceDefinition = metadata.BaseResource("Day", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"actual_minutes":          metadata.IntField("ActualMinutes", "actual_minutes", "0"),
	"calculation_json":        metadata.JSONField("CalculationJson", "calculation_json"),
	"calculation_version":     metadata.IntField("CalculationVersion", "calculation_version", "1"),
	"overtime_minutes":        metadata.IntField("OvertimeMinutes", "overtime_minutes", "0"),
	"payable_minutes":         metadata.IntField("PayableMinutes", "payable_minutes", "0"),
	"person_id":               metadata.StringField("PersonID", "person_id", ""),
	"policy_version_id":       metadata.StringField("PolicyVersionID", "policy_version_id", ""),
	"regional_snapshot":       metadata.JSONField("RegionalSnapshot", "regional_snapshot"),
	"scheduled_minutes":       metadata.IntField("ScheduledMinutes", "scheduled_minutes", "0"),
	"status":                  metadata.EnumField("Status", "status", []string{"OPEN", "CALCULATED", "EXCEPTION", "FINALIZED", "REOPENED"}),
	"work_date":               metadata.TimeField("WorkDate", "work_date"),
	"created_by":              metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":              metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"absence_minutes":         metadata.IntField("AbsenceMinutes", "absence_minutes", "0"),
	"assignment_id":           metadata.UUIDField("AssignmentID", "assignment_id", false),
	"break_minutes":           metadata.IntField("BreakMinutes", "break_minutes", "0"),
	"calendar_id":             metadata.UUIDField("CalendarID", "calendar_id", true),
	"early_departure_minutes": metadata.IntField("EarlyDepartureMinutes", "early_departure_minutes", "0"),
	"employee_id":             metadata.UUIDField("EmployeeID", "employee_id", false),
	"employment_id":           metadata.UUIDField("EmploymentID", "employment_id", false),
	"finalized_at":            metadata.NullableTimeField("FinalizedAt", "finalized_at"),
	"finalized_by":            metadata.UUIDField("FinalizedBy", "finalized_by", true),
	"first_in_at":             metadata.NullableTimeField("FirstInAt", "first_in_at"),
	"last_out_at":             metadata.NullableTimeField("LastOutAt", "last_out_at"),
	"late_minutes":            metadata.IntField("LateMinutes", "late_minutes", "0"),
	"shift_id":                metadata.UUIDField("ShiftID", "shift_id", true),
	"work_schedule_id":        metadata.UUIDField("WorkScheduleID", "work_schedule_id", true),
})
