package readinessmetric

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "readiness_metrics"

var ResourceDefinition = metadata.BaseResource("ReadinessMetric", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"learner_id":        metadata.StringField("LearnerID", "learner_id", ""),
	"completion_score":  metadata.NumericField("CompletionScore", "completion_score", false),
	"accuracy_score":    metadata.NumericField("AccuracyScore", "accuracy_score", false),
	"recency_score":     metadata.NumericField("RecencyScore", "recency_score", false),
	"coverage_score":    metadata.NumericField("CoverageScore", "coverage_score", false),
	"score":             metadata.NumericField("Score", "score", false),
	"insufficient_data": metadata.BoolField("InsufficientData", "insufficient_data", "false"),
	"calculated_at":     metadata.TimeField("CalculatedAt", "calculated_at"),
	"snapshot_json":     metadata.JSONField("SnapshotJson", "snapshot_json"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
