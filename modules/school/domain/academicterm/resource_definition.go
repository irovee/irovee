package academicterm

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "academic_terms"

var ResourceDefinition = metadata.BaseResource("AcademicTerm", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"academic_year_id":        metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"attendance_end_date":     metadata.NullableTimeField("AttendanceEndDate", "attendance_end_date"),
	"attendance_start_date":   metadata.NullableTimeField("AttendanceStartDate", "attendance_start_date"),
	"code":                    metadata.StringField("Code", "code", ""),
	"end_date":                metadata.TimeField("EndDate", "end_date"),
	"grading_end_date":        metadata.NullableTimeField("GradingEndDate", "grading_end_date"),
	"grading_start_date":      metadata.NullableTimeField("GradingStartDate", "grading_start_date"),
	"lock_status":             metadata.EnumField("LockStatus", "lock_status", []string{"UNLOCKED", "LOCKED"}),
	"locked_at":               metadata.NullableTimeField("LockedAt", "locked_at"),
	"locked_by":               metadata.UUIDField("LockedBy", "locked_by", true),
	"name":                    metadata.StringField("Name", "name", ""),
	"result_publication_date": metadata.NullableTimeField("ResultPublicationDate", "result_publication_date"),
	"school_id":               metadata.UUIDField("SchoolID", "school_id", false),
	"start_date":              metadata.TimeField("StartDate", "start_date"),
	"status":                  metadata.EnumField("Status", "status", []string{"PLANNED", "ACTIVE", "CLOSED"}),
	"term_number":             metadata.IntField("TermNumber", "term_number", ""),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
