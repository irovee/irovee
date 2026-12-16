package calendar

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "calendars"

var ResourceDefinition = metadata.BaseResource("Calendar", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"calendar_type": metadata.EnumField("CalendarType", "calendar_type", []string{"working", "holiday", "rotating", "academic", "clinical", "event"}),
	"code":          metadata.StringField("Code", "code", ""),
	"country_code":  metadata.NullableStringField("CountryCode", "country_code"),
	"holidays":      metadata.JSONField("Holidays", "holidays"),
	"name":          metadata.StringField("Name", "name", ""),
	"status":        metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"weekend_days":  metadata.JSONField("WeekendDays", "weekend_days"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"country_id":    metadata.UUIDField("CountryID", "country_id", true),
})
