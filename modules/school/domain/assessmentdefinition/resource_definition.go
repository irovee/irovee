package assessmentdefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assessment_definitions"

var ResourceDefinition = metadata.BaseResource("AssessmentDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"academic_term_id":   metadata.UUIDField("AcademicTermID", "academic_term_id", false),
	"academic_year_id":   metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"assessment_type_id": metadata.UUIDField("AssessmentTypeID", "assessment_type_id", true),
	"code":               metadata.StringField("Code", "code", ""),
	"course_offering_id": metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"grading_scale_id":   metadata.UUIDField("GradingScaleID", "grading_scale_id", true),
	"maximum_score":      metadata.NumericField("MaximumScore", "maximum_score", false),
	"name":               metadata.StringField("Name", "name", ""),
	"school_id":          metadata.UUIDField("SchoolID", "school_id", false),
	"status":             metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "CLOSED", "CANCELLED"}),
	"version":            metadata.BigIntField("Version", "version", false),
	"weight_percentage":  metadata.NumericField("WeightPercentage", "weight_percentage", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
