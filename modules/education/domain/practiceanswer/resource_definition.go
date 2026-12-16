package practiceanswer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "practice_answers"

var ResourceDefinition = metadata.BaseResource("PracticeAnswer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"practice_session_id":   metadata.StringField("PracticeSessionID", "practice_session_id", ""),
	"learner_id":            metadata.StringField("LearnerID", "learner_id", ""),
	"question_version_id":   metadata.StringField("QuestionVersionID", "question_version_id", ""),
	"question_index":        metadata.IntField("QuestionIndex", "question_index", ""),
	"question_type":         metadata.NullableStringField("QuestionType", "question_type"),
	"answer_json":           metadata.JSONField("AnswerJson", "answer_json"),
	"idempotency_key":       metadata.NullableStringField("IdempotencyKey", "idempotency_key"),
	"idempotency_hash":      metadata.NullableStringField("IdempotencyHash", "idempotency_hash"),
	"status":                metadata.StringField("Status", "status", ""),
	"score_raw":             metadata.FloatField("ScoreRaw", "score_raw", true),
	"is_correct":            metadata.NullableBoolField("IsCorrect", "is_correct"),
	"manual_review_pending": metadata.BoolField("ManualReviewPending", "manual_review_pending", "false"),
	"submitted_at":          metadata.TimeField("SubmittedAt", "submitted_at"),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
