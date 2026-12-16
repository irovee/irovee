package availabilityrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "availability_rules"

var ResourceDefinition = metadata.BaseResource("AvailabilityRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"active":                metadata.BoolField("Active", "active", "true"),
	"effective_from":        metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_until":       metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"end_time":              metadata.StringField("EndTime", "end_time", ""),
	"resource_id":           metadata.StringField("ResourceID", "resource_id", ""),
	"slot_interval_minutes": metadata.IntField("SlotIntervalMinutes", "slot_interval_minutes", "15"),
	"start_time":            metadata.StringField("StartTime", "start_time", ""),
	"timezone":              metadata.StringField("Timezone", "timezone", ""),
	"weekday":               metadata.IntField("Weekday", "weekday", ""),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
})
