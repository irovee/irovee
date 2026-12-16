package termsubjectresult

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "term_subject_results"

var ResourceDefinition = metadata.BaseResource("TermSubjectResult", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"academic_term_id":      metadata.UUIDField("AcademicTermID", "academic_term_id", false),
	"course_offering_id":    metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"grade_code":            metadata.NullableStringField("GradeCode", "grade_code"),
	"maximum_score":         metadata.NumericField("MaximumScore", "maximum_score", true),
	"remarks":               metadata.TextField("Remarks", "remarks"),
	"score":                 metadata.NumericField("Score", "score", true),
	"status":                metadata.EnumField("Status", "status", []string{"DRAFT", "VERIFIED", "PUBLISHED"}),
	"student_enrollment_id": metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", false),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
