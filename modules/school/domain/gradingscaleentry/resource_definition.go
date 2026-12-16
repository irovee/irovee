package gradingscaleentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "grading_scale_entries"

var ResourceDefinition = metadata.BaseResource("GradingScaleEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"display_order":    metadata.IntField("DisplayOrder", "display_order", "0"),
	"grade_code":       metadata.StringField("GradeCode", "grade_code", ""),
	"grade_point":      metadata.NumericField("GradePoint", "grade_point", true),
	"grading_scale_id": metadata.UUIDField("GradingScaleID", "grading_scale_id", false),
	"is_passing":       metadata.BoolField("IsPassing", "is_passing", "true"),
	"label":            metadata.StringField("Label", "label", ""),
	"maximum_score":    metadata.NumericField("MaximumScore", "maximum_score", false),
	"minimum_score":    metadata.NumericField("MinimumScore", "minimum_score", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
