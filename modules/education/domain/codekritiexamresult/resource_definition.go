package codekritiexamresult

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_results"

var ResourceDefinition = metadata.BaseResource("CodekritiExamResult", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"attempt_id":     metadata.StringField("AttemptID", "attempt_id", ""),
	"candidate_id":   metadata.StringField("CandidateID", "candidate_id", ""),
	"grade":          metadata.NullableStringField("Grade", "grade"),
	"passed":         metadata.BoolField("Passed", "passed", "false"),
	"percentage":     metadata.FloatField("Percentage", "percentage", true),
	"published_at":   metadata.NullableTimeField("PublishedAt", "published_at"),
	"raw_score":      metadata.FloatField("RawScore", "raw_score", true),
	"result_details": metadata.JSONField("ResultDetails", "result_details"),
	"scaled_score":   metadata.FloatField("ScaledScore", "scaled_score", true),
	"status":         metadata.EnumField("Status", "status", []string{"provisional", "moderation", "finalized", "published", "withheld", "voided"}),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
