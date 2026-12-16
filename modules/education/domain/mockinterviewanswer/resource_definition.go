package mockinterviewanswer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mock_interview_answers"

var ResourceDefinition = metadata.BaseResource("MockInterviewAnswer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"attempt_id":          metadata.StringField("AttemptID", "attempt_id", ""),
	"learner_id":          metadata.StringField("LearnerID", "learner_id", ""),
	"question_version_id": metadata.StringField("QuestionVersionID", "question_version_id", ""),
	"round_key":           metadata.StringField("RoundKey", "round_key", ""),
	"question_index":      metadata.IntField("QuestionIndex", "question_index", "0"),
	"answer_json":         metadata.JSONField("AnswerJson", "answer_json"),
	"notes_json":          metadata.JSONField("NotesJson", "notes_json"),
	"idempotency_key":     metadata.NullableStringField("IdempotencyKey", "idempotency_key"),
	"idempotency_hash":    metadata.NullableStringField("IdempotencyHash", "idempotency_hash"),
	"submitted_at":        metadata.TimeField("SubmittedAt", "submitted_at"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
