package analytic

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "analytics"

var ResourceDefinition = metadata.BaseResource("Analytic", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"provider":     metadata.StringField("Provider", "provider", ""),
	"profile_id":   metadata.NullableStringField("ProfileID", "profile_id"),
	"post_id":      metadata.NullableStringField("PostID", "post_id"),
	"period_start": metadata.NullableStringField("PeriodStart", "period_start"),
	"period_end":   metadata.NullableStringField("PeriodEnd", "period_end"),
	"metrics_json": metadata.JSONField("MetricsJson", "metrics_json"),
	"status":       metadata.StringField("Status", "status", ""),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
})
