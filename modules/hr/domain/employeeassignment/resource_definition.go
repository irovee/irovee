package employeeassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_assignments"

var ResourceDefinition = metadata.BaseResource("EmployeeAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                         metadata.LegacyTenantField(false),
	"assignment_number":                 metadata.StringField("AssignmentNumber", "assignment_number", ""),
	"assignment_type":                   metadata.EnumField("AssignmentType", "assignment_type", []string{"REGULAR", "TEMPORARY", "SECONDMENT", "PROJECT", "ACTING", "ADDITIONAL"}),
	"change_reason_id":                  metadata.UUIDField("ChangeReasonID", "change_reason_id", true),
	"designation_id":                    metadata.UUIDField("DesignationID", "designation_id", true),
	"dotted_line_manager_assignment_id": metadata.UUIDField("DottedLineManagerAssignmentID", "dotted_line_manager_assignment_id", true),
	"effective_from":                    metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                      metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employment_id":                     metadata.UUIDField("EmploymentID", "employment_id", false),
	"establishment_id":                  metadata.UUIDField("EstablishmentID", "establishment_id", true),
	"fte":                               metadata.NumericField("Fte", "fte", false),
	"grade_id":                          metadata.UUIDField("GradeID", "grade_id", true),
	"grade_level_id":                    metadata.UUIDField("GradeLevelID", "grade_level_id", true),
	"holiday_calendar_id":               metadata.UUIDField("HolidayCalendarID", "holiday_calendar_id", true),
	"is_primary":                        metadata.BoolField("IsPrimary", "is_primary", "true"),
	"job_id":                            metadata.UUIDField("JobID", "job_id", true),
	"legal_entity_id":                   metadata.UUIDField("LegalEntityID", "legal_entity_id", false),
	"manager_assignment_id":             metadata.UUIDField("ManagerAssignmentID", "manager_assignment_id", true),
	"position_id":                       metadata.UUIDField("PositionID", "position_id", true),
	"remote_work_type_id":               metadata.UUIDField("RemoteWorkTypeID", "remote_work_type_id", true),
	"shift_id":                          metadata.UUIDField("ShiftID", "shift_id", true),
	"source_transaction_id":             metadata.UUIDField("SourceTransactionID", "source_transaction_id", true),
	"status":                            metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "CLOSED", "CANCELLED"}),
	"version":                           metadata.BigIntField("Version", "version", false),
	"work_location_id":                  metadata.UUIDField("WorkLocationID", "work_location_id", true),
	"work_schedule_id":                  metadata.UUIDField("WorkScheduleID", "work_schedule_id", true),
	"working_hours_per_week":            metadata.NumericField("WorkingHoursPerWeek", "working_hours_per_week", true),
	"created_by":                        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
