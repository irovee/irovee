package codekritiexamresponse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_responses"

var ResourceDefinition = metadata.BaseResource("CodekritiExamResponse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"attempt_id":      metadata.StringField("AttemptID", "attempt_id", ""),
	"grading_details": metadata.JSONField("GradingDetails", "grading_details"),
	"item_version_id": metadata.StringField("ItemVersionID", "item_version_id", ""),
	"response":        metadata.JSONField("Response", "response"),
	"saved_at":        metadata.TimeField("SavedAt", "saved_at"),
	"score":           metadata.FloatField("Score", "score", true),
	"sequence":        metadata.BigIntField("Sequence", "sequence", false),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "saved", "submitted", "invalidated", "graded"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
