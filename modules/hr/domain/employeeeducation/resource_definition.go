package employeeeducation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_educations"

var ResourceDefinition = metadata.BaseResource("EmployeeEducation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"completion_date":     metadata.NullableTimeField("CompletionDate", "completion_date"),
	"country_code":        metadata.NullableStringField("CountryCode", "country_code"),
	"document_id":         metadata.UUIDField("DocumentID", "document_id", true),
	"education_status_id": metadata.UUIDField("EducationStatusID", "education_status_id", true),
	"employee_id":         metadata.UUIDField("EmployeeID", "employee_id", true),
	"end_date":            metadata.NullableTimeField("EndDate", "end_date"),
	"field_of_study_id":   metadata.UUIDField("FieldOfStudyID", "field_of_study_id", true),
	"grade_text":          metadata.NullableStringField("GradeText", "grade_text"),
	"institution_id":      metadata.UUIDField("InstitutionID", "institution_id", true),
	"is_verified":         metadata.BoolField("IsVerified", "is_verified", "false"),
	"maximum_score":       metadata.NumericField("MaximumScore", "maximum_score", true),
	"qualification_id":    metadata.UUIDField("QualificationID", "qualification_id", true),
	"result_type_id":      metadata.UUIDField("ResultTypeID", "result_type_id", true),
	"score":               metadata.NumericField("Score", "score", true),
	"start_date":          metadata.NullableTimeField("StartDate", "start_date"),
	"verified_at":         metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"verified_by":         metadata.UUIDField("VerifiedBy", "verified_by", true),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
