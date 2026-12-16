package studentenrollment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "student_enrollments"

var ResourceDefinition = metadata.BaseResource("StudentEnrollment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"academic_year_id":             metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"campus_id":                    metadata.UUIDField("CampusID", "campus_id", true),
	"class_group_id":               metadata.UUIDField("ClassGroupID", "class_group_id", false),
	"class_roll_number":            metadata.NullableStringField("ClassRollNumber", "class_roll_number"),
	"curriculum_id":                metadata.UUIDField("CurriculumID", "curriculum_id", true),
	"end_date":                     metadata.NullableTimeField("EndDate", "end_date"),
	"enrollment_date":              metadata.TimeField("EnrollmentDate", "enrollment_date"),
	"enrollment_number":            metadata.StringField("EnrollmentNumber", "enrollment_number", ""),
	"enrollment_type":              metadata.EnumField("EnrollmentType", "enrollment_type", []string{"REGULAR", "TRANSFER", "REPEAT", "EXCHANGE"}),
	"exit_reason_id":               metadata.UUIDField("ExitReasonID", "exit_reason_id", true),
	"instruction_language_id":      metadata.UUIDField("InstructionLanguageID", "instruction_language_id", true),
	"promoted_to_enrollment_id":    metadata.UUIDField("PromotedToEnrollmentID", "promoted_to_enrollment_id", true),
	"promotion_from_enrollment_id": metadata.UUIDField("PromotionFromEnrollmentID", "promotion_from_enrollment_id", true),
	"promotion_status":             metadata.NullableStringField("PromotionStatus", "promotion_status"),
	"school_id":                    metadata.UUIDField("SchoolID", "school_id", false),
	"start_date":                   metadata.TimeField("StartDate", "start_date"),
	"status":                       metadata.EnumField("Status", "status", []string{"PLANNED", "ACTIVE", "COMPLETED", "WITHDRAWN", "CANCELLED"}),
	"student_admission_id":         metadata.UUIDField("StudentAdmissionID", "student_admission_id", false),
	"student_id":                   metadata.UUIDField("StudentID", "student_id", false),
	"version":                      metadata.BigIntField("Version", "version", false),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
