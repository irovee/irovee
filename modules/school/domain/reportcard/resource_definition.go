package reportcard

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "report_cards"

var ResourceDefinition = metadata.BaseResource("ReportCard", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"academic_term_id":      metadata.UUIDField("AcademicTermID", "academic_term_id", false),
	"academic_year_id":      metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"overall_grade_code":    metadata.NullableStringField("OverallGradeCode", "overall_grade_code"),
	"overall_score":         metadata.NumericField("OverallScore", "overall_score", true),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":          metadata.UUIDField("PublishedBy", "published_by", true),
	"school_id":             metadata.UUIDField("SchoolID", "school_id", false),
	"status":                metadata.EnumField("Status", "status", []string{"DRAFT", "VERIFIED", "PUBLISHED", "REVOKED"}),
	"student_enrollment_id": metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", false),
	"summary":               metadata.TextField("Summary", "summary"),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
