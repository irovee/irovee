package livestockhealthevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "livestock_health_events"

var ResourceDefinition = metadata.BaseResource("LivestockHealthEvent", TableName, map[string]metadata.FieldDefinition{
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":         metadata.LegacyTenantField(false),
	"livestock_id":      metadata.StringField("LivestockID", "livestock_id", ""),
	"event_type":        metadata.EnumField("EventType", "event_type", []string{"observation", "treatment", "vaccination", "quarantine", "mortality", "recovery"}),
	"event_date":        metadata.TimeField("EventDate", "event_date"),
	"treatment_name":    metadata.NullableStringField("TreatmentName", "treatment_name"),
	"head_count_impact": metadata.IntField("HeadCountImpact", "head_count_impact", "0"),
	"notes":             metadata.TextField("Notes", "notes"),
})
