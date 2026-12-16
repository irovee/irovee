package reportcardline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "report_card_lines"

var ResourceDefinition = metadata.BaseResource("ReportCardLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"course_offering_id":     metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"display_order":          metadata.IntField("DisplayOrder", "display_order", "0"),
	"grade_code":             metadata.NullableStringField("GradeCode", "grade_code"),
	"maximum_score":          metadata.NumericField("MaximumScore", "maximum_score", true),
	"report_card_id":         metadata.UUIDField("ReportCardID", "report_card_id", false),
	"score":                  metadata.NumericField("Score", "score", true),
	"teacher_remarks":        metadata.TextField("TeacherRemarks", "teacher_remarks"),
	"term_subject_result_id": metadata.UUIDField("TermSubjectResultID", "term_subject_result_id", true),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
