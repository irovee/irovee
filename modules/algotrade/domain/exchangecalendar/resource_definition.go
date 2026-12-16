package exchangecalendar

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exchange_calendars"

var ResourceDefinition = metadata.BaseResource("ExchangeCalendar", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"calendar_code":   metadata.TextField("CalendarCode", "calendar_code"),
	"exchange_id":     metadata.UUIDField("ExchangeID", "exchange_id", false),
	"source_checksum": metadata.TextField("SourceChecksum", "source_checksum"),
	"source_ref":      metadata.TextField("SourceRef", "source_ref"),
	"timezone_ref":    metadata.TextField("TimezoneRef", "timezone_ref"),
	"valid_from":      metadata.TimeField("ValidFrom", "valid_from"),
	"valid_to":        metadata.TimeField("ValidTo", "valid_to"),
	"version":         metadata.IntField("Version", "version", ""),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
