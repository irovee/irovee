package testanswer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "test_answers"

var ResourceDefinition = metadata.BaseResource("TestAnswer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"test_attempt_id":       metadata.StringField("TestAttemptID", "test_attempt_id", ""),
	"learner_id":            metadata.StringField("LearnerID", "learner_id", ""),
	"test_version_id":       metadata.StringField("TestVersionID", "test_version_id", ""),
	"question_version_id":   metadata.StringField("QuestionVersionID", "question_version_id", ""),
	"section_key":           metadata.StringField("SectionKey", "section_key", ""),
	"question_index":        metadata.IntField("QuestionIndex", "question_index", "0"),
	"question_type":         metadata.StringField("QuestionType", "question_type", ""),
	"answer_json":           metadata.JSONField("AnswerJson", "answer_json"),
	"idempotency_key":       metadata.NullableStringField("IdempotencyKey", "idempotency_key"),
	"idempotency_hash":      metadata.NullableStringField("IdempotencyHash", "idempotency_hash"),
	"status":                metadata.StringField("Status", "status", ""),
	"score_raw":             metadata.NumericField("ScoreRaw", "score_raw", true),
	"is_correct":            metadata.NullableBoolField("IsCorrect", "is_correct"),
	"manual_review_pending": metadata.BoolField("ManualReviewPending", "manual_review_pending", "false"),
	"submitted_at":          metadata.TimeField("SubmittedAt", "submitted_at"),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
