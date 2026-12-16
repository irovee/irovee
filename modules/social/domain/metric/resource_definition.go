package metric

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "metrics"

var ResourceDefinition = metadata.BaseResource("Metric", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"analytics_id": metadata.StringField("AnalyticsID", "analytics_id", ""),
	"metric_key":   metadata.StringField("MetricKey", "metric_key", ""),
	"metric_value": metadata.NumericField("MetricValue", "metric_value", false),
	"unit":         metadata.NullableStringField("Unit", "unit"),
	"captured_at":  metadata.NullableStringField("CapturedAt", "captured_at"),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
})
