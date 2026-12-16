package supplierperformancereview

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_performance_reviews"

var ResourceDefinition = metadata.BaseResource("SupplierPerformanceReview", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"status":                metadata.StringField("Status", "status", ""),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":        metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":        metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":           metadata.UUIDField("SupplierID", "supplier_id", false),
	"review_period_start":   metadata.TimeField("ReviewPeriodStart", "review_period_start"),
	"review_period_end":     metadata.TimeField("ReviewPeriodEnd", "review_period_end"),
	"source_watermark":      metadata.StringField("SourceWatermark", "source_watermark", ""),
	"metric_values":         metadata.JSONField("MetricValues", "metric_values"),
	"overall_score":         metadata.NumericField("OverallScore", "overall_score", true),
	"rating":                metadata.NullableStringField("Rating", "rating"),
	"workflow_decision_ref": metadata.NullableStringField("WorkflowDecisionRef", "workflow_decision_ref"),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
})
