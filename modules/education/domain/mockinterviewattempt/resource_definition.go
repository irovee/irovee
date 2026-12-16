package mockinterviewattempt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mock_interview_attempts"

var ResourceDefinition = metadata.BaseResource("MockInterviewAttempt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"mock_interview_id":         metadata.StringField("MockInterviewID", "mock_interview_id", ""),
	"mock_interview_version_id": metadata.StringField("MockInterviewVersionID", "mock_interview_version_id", ""),
	"interview_pack_version_id": metadata.StringField("InterviewPackVersionID", "interview_pack_version_id", ""),
	"learner_id":                metadata.StringField("LearnerID", "learner_id", ""),
	"interviewer_id":            metadata.NullableStringField("InterviewerID", "interviewer_id"),
	"review_policy":             metadata.StringField("ReviewPolicy", "review_policy", ""),
	"status":                    metadata.StringField("Status", "status", ""),
	"question_version_ids":      metadata.JSONField("QuestionVersionIds", "question_version_ids"),
	"rounds_json":               metadata.JSONField("RoundsJson", "rounds_json"),
	"started_at":                metadata.TimeField("StartedAt", "started_at"),
	"submitted_at":              metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"feedback_submitted_at":     metadata.NullableTimeField("FeedbackSubmittedAt", "feedback_submitted_at"),
	"result_json":               metadata.JSONField("ResultJson", "result_json"),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
