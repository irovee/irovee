package manualscore

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "manual_scores"

var ResourceDefinition = metadata.BaseResource("ManualScore", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"target_type":         metadata.StringField("TargetType", "target_type", ""),
	"target_id":           metadata.StringField("TargetID", "target_id", ""),
	"attempt_id":          metadata.StringField("AttemptID", "attempt_id", ""),
	"question_version_id": metadata.StringField("QuestionVersionID", "question_version_id", ""),
	"learner_id":          metadata.StringField("LearnerID", "learner_id", ""),
	"scorer_id":           metadata.StringField("ScorerID", "scorer_id", ""),
	"score":               metadata.NumericField("Score", "score", true),
	"status":              metadata.StringField("Status", "status", ""),
	"feedback":            metadata.TextField("Feedback", "feedback"),
	"rubric_json":         metadata.JSONField("RubricJson", "rubric_json"),
	"idempotency_key":     metadata.NullableStringField("IdempotencyKey", "idempotency_key"),
	"voided_at":           metadata.NullableTimeField("VoidedAt", "voided_at"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
