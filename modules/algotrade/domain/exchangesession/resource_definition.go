package exchangesession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exchange_sessions"

var ResourceDefinition = metadata.BaseResource("ExchangeSession", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"calendar_id":          metadata.UUIDField("CalendarID", "calendar_id", false),
	"closes_at":            metadata.TimeField("ClosesAt", "closes_at"),
	"entry_cutoff_at":      metadata.TimeField("EntryCutoffAt", "entry_cutoff_at"),
	"opens_at":             metadata.TimeField("OpensAt", "opens_at"),
	"session_date":         metadata.TimeField("SessionDate", "session_date"),
	"session_type":         metadata.TextField("SessionType", "session_type"),
	"settlement_cutoff_at": metadata.NullableTimeField("SettlementCutoffAt", "settlement_cutoff_at"),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
