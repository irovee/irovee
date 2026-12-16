package calendarday

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "calendar_days"

var ResourceDefinition = metadata.BaseResource("CalendarDay", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"calendar_date":     metadata.TimeField("CalendarDate", "calendar_date"),
	"calendar_id":       metadata.UUIDField("CalendarID", "calendar_id", false),
	"day_type":          metadata.EnumField("DayType", "day_type", []string{"WORKING", "WEEKEND", "HOLIDAY", "OPTIONAL_HOLIDAY", "NON_WORKING"}),
	"holiday_name":      metadata.NullableStringField("HolidayName", "holiday_name"),
	"is_half_day":       metadata.BoolField("IsHalfDay", "is_half_day", "false"),
	"is_optional":       metadata.BoolField("IsOptional", "is_optional", "false"),
	"shift_override_id": metadata.UUIDField("ShiftOverrideID", "shift_override_id", true),
	"working_minutes":   metadata.IntField("WorkingMinutes", "working_minutes", "0"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
