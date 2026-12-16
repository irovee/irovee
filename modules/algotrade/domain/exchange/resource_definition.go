package exchange

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exchanges"

var ResourceDefinition = metadata.BaseResource("Exchange", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"country":          metadata.NullableStringField("Country", "country"),
	"data":             metadata.JSONField("Data", "data"),
	"exchange_code":    metadata.StringField("ExchangeCode", "exchange_code", ""),
	"metadata":         metadata.JSONField("Metadata", "metadata"),
	"mic":              metadata.NullableStringField("Mic", "mic"),
	"name":             metadata.StringField("Name", "name", ""),
	"provider":         metadata.StringField("Provider", "provider", ""),
	"status":           metadata.StringField("Status", "status", ""),
	"timezone":         metadata.StringField("Timezone", "timezone", ""),
	"trading_calendar": metadata.JSONField("TradingCalendar", "trading_calendar"),
	"created_by":       metadata.TextField("CreatedBy", "created_by"),
	"updated_by":       metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
