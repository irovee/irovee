package exchangesessionexception

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exchange_session_exceptions"

var ResourceDefinition = metadata.BaseResource("ExchangeSessionException", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"announced_at":           metadata.TimeField("AnnouncedAt", "announced_at"),
	"calendar_id":            metadata.UUIDField("CalendarID", "calendar_id", false),
	"exception_type":         metadata.TextField("ExceptionType", "exception_type"),
	"replacement_session_id": metadata.UUIDField("ReplacementSessionID", "replacement_session_id", true),
	"session_date":           metadata.TimeField("SessionDate", "session_date"),
	"source_ref":             metadata.TextField("SourceRef", "source_ref"),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
