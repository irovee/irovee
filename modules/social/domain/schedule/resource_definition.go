package schedule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "schedules"

var ResourceDefinition = metadata.BaseResource("Schedule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"name":         metadata.StringField("Name", "name", ""),
	"timezone":     metadata.StringField("Timezone", "timezone", ""),
	"days_of_week": metadata.JSONField("DaysOfWeek", "days_of_week"),
	"time_of_day":  metadata.StringField("TimeOfDay", "time_of_day", ""),
	"status":       metadata.StringField("Status", "status", ""),
	"metadata":     metadata.JSONField("Metadata", "metadata"),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
	"profile_id":   metadata.NullableStringField("ProfileID", "profile_id"),
})
