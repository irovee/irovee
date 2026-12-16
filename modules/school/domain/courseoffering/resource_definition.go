package courseoffering

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "course_offerings"

var ResourceDefinition = metadata.BaseResource("CourseOffering", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"academic_term_id":         metadata.UUIDField("AcademicTermID", "academic_term_id", true),
	"academic_year_id":         metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"attendance_policy_id":     metadata.UUIDField("AttendancePolicyID", "attendance_policy_id", true),
	"campus_id":                metadata.UUIDField("CampusID", "campus_id", true),
	"capacity":                 metadata.NullableIntField("Capacity", "capacity"),
	"class_group_id":           metadata.UUIDField("ClassGroupID", "class_group_id", true),
	"code":                     metadata.StringField("Code", "code", ""),
	"curriculum_subject_id":    metadata.UUIDField("CurriculumSubjectID", "curriculum_subject_id", true),
	"delivery_mode":            metadata.EnumField("DeliveryMode", "delivery_mode", []string{"IN_PERSON", "ONLINE", "HYBRID"}),
	"end_date":                 metadata.NullableTimeField("EndDate", "end_date"),
	"grading_scale_id":         metadata.UUIDField("GradingScaleID", "grading_scale_id", true),
	"instruction_language_id":  metadata.UUIDField("InstructionLanguageID", "instruction_language_id", true),
	"primary_teacher_staff_id": metadata.UUIDField("PrimaryTeacherStaffID", "primary_teacher_staff_id", true),
	"school_id":                metadata.UUIDField("SchoolID", "school_id", false),
	"start_date":               metadata.TimeField("StartDate", "start_date"),
	"status":                   metadata.EnumField("Status", "status", []string{"PLANNED", "ACTIVE", "COMPLETED", "CANCELLED"}),
	"subject_id":               metadata.UUIDField("SubjectID", "subject_id", false),
	"version":                  metadata.BigIntField("Version", "version", false),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
