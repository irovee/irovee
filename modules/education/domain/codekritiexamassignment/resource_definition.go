package codekritiexamassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_assignments"

var ResourceDefinition = metadata.BaseResource("CodekritiExamAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"eligibility_policy": metadata.JSONField("EligibilityPolicy", "eligibility_policy"),
	"exam_id":            metadata.StringField("ExamID", "exam_id", ""),
	"result_callback":    metadata.JSONField("ResultCallback", "result_callback"),
	"source_module":      metadata.NullableStringField("SourceModule", "source_module"),
	"source_reference":   metadata.NullableStringField("SourceReference", "source_reference"),
	"status":             metadata.EnumField("Status", "status", []string{"active", "suspended", "completed", "cancelled"}),
	"window_id":          metadata.StringField("WindowID", "window_id", ""),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
