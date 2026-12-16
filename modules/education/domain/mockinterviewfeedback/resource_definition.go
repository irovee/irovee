package mockinterviewfeedback

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mock_interview_feedback"

var ResourceDefinition = metadata.BaseResource("MockInterviewFeedback", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"attempt_id":    metadata.StringField("AttemptID", "attempt_id", ""),
	"scorer_id":     metadata.StringField("ScorerID", "scorer_id", ""),
	"overall_score": metadata.NumericField("OverallScore", "overall_score", false),
	"feedback":      metadata.TextField("Feedback", "feedback"),
	"feedback_json": metadata.JSONField("FeedbackJson", "feedback_json"),
	"submitted_at":  metadata.TimeField("SubmittedAt", "submitted_at"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
