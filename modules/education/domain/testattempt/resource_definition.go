package testattempt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "test_attempts"

var ResourceDefinition = metadata.BaseResource("TestAttempt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"test_id":               metadata.StringField("TestID", "test_id", ""),
	"test_version_id":       metadata.StringField("TestVersionID", "test_version_id", ""),
	"learner_id":            metadata.StringField("LearnerID", "learner_id", ""),
	"review_policy":         metadata.StringField("ReviewPolicy", "review_policy", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"duration_seconds":      metadata.IntField("DurationSeconds", "duration_seconds", "0"),
	"grace_seconds":         metadata.IntField("GraceSeconds", "grace_seconds", "0"),
	"sections_json":         metadata.JSONField("SectionsJson", "sections_json"),
	"question_version_ids":  metadata.JSONField("QuestionVersionIds", "question_version_ids"),
	"started_at":            metadata.TimeField("StartedAt", "started_at"),
	"expires_at":            metadata.TimeField("ExpiresAt", "expires_at"),
	"submitted_at":          metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"provisional_score":     metadata.NumericField("ProvisionalScore", "provisional_score", true),
	"final_score":           metadata.NumericField("FinalScore", "final_score", true),
	"manual_review_pending": metadata.BoolField("ManualReviewPending", "manual_review_pending", "false"),
	"result_json":           metadata.JSONField("ResultJson", "result_json"),
	"submission_token":      metadata.NullableStringField("SubmissionToken", "submission_token"),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
