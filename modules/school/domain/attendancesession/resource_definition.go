package attendancesession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "attendance_sessions"

var ResourceDefinition = metadata.BaseResource("AttendanceSession", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"academic_term_id":   metadata.UUIDField("AcademicTermID", "academic_term_id", true),
	"academic_year_id":   metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"class_group_id":     metadata.UUIDField("ClassGroupID", "class_group_id", false),
	"course_offering_id": metadata.UUIDField("CourseOfferingID", "course_offering_id", true),
	"ends_at":            metadata.NullableTimeField("EndsAt", "ends_at"),
	"locked_at":          metadata.NullableTimeField("LockedAt", "locked_at"),
	"locked_by":          metadata.UUIDField("LockedBy", "locked_by", true),
	"school_id":          metadata.UUIDField("SchoolID", "school_id", false),
	"session_date":       metadata.TimeField("SessionDate", "session_date"),
	"session_type":       metadata.EnumField("SessionType", "session_type", []string{"DAILY", "PERIOD", "EXAMINATION"}),
	"starts_at":          metadata.TimeField("StartsAt", "starts_at"),
	"status":             metadata.EnumField("Status", "status", []string{"PLANNED", "OPEN", "LOCKED", "CANCELLED"}),
	"version":            metadata.BigIntField("Version", "version", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
