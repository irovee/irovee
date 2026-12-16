package practicesession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "practice_sessions"

var ResourceDefinition = metadata.BaseResource("PracticeSession", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"learner_id":           metadata.StringField("LearnerID", "learner_id", ""),
	"source_type":          metadata.StringField("SourceType", "source_type", ""),
	"filters_json":         metadata.JSONField("FiltersJson", "filters_json"),
	"question_version_ids": metadata.JSONField("QuestionVersionIds", "question_version_ids"),
	"review_policy":        metadata.StringField("ReviewPolicy", "review_policy", ""),
	"status":               metadata.StringField("Status", "status", ""),
	"current_index":        metadata.IntField("CurrentIndex", "current_index", "0"),
	"question_count":       metadata.IntField("QuestionCount", "question_count", "0"),
	"answered_count":       metadata.IntField("AnsweredCount", "answered_count", "0"),
	"skipped_count":        metadata.IntField("SkippedCount", "skipped_count", "0"),
	"auto_graded_count":    metadata.IntField("AutoGradedCount", "auto_graded_count", "0"),
	"manual_review_count":  metadata.IntField("ManualReviewCount", "manual_review_count", "0"),
	"correct_count":        metadata.IntField("CorrectCount", "correct_count", "0"),
	"score_earned":         metadata.FloatField("ScoreEarned", "score_earned", false),
	"started_at":           metadata.TimeField("StartedAt", "started_at"),
	"completed_at":         metadata.NullableTimeField("CompletedAt", "completed_at"),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
