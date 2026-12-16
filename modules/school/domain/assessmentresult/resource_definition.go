package assessmentresult

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assessment_results"

var ResourceDefinition = metadata.BaseResource("AssessmentResult", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"assessment_component_id": metadata.UUIDField("AssessmentComponentID", "assessment_component_id", true),
	"assessment_schedule_id":  metadata.UUIDField("AssessmentScheduleID", "assessment_schedule_id", false),
	"course_offering_id":      metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"grade_code":              metadata.NullableStringField("GradeCode", "grade_code"),
	"graded_at":               metadata.TimeField("GradedAt", "graded_at"),
	"graded_by":               metadata.UUIDField("GradedBy", "graded_by", false),
	"maximum_score":           metadata.NumericField("MaximumScore", "maximum_score", false),
	"published_at":            metadata.NullableTimeField("PublishedAt", "published_at"),
	"remarks":                 metadata.TextField("Remarks", "remarks"),
	"score":                   metadata.NumericField("Score", "score", false),
	"status":                  metadata.EnumField("Status", "status", []string{"DRAFT", "VERIFIED", "PUBLISHED", "VOID"}),
	"student_enrollment_id":   metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", false),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
