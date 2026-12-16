package markettick

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "market_ticks"

var ResourceDefinition = metadata.BaseResource("MarketTick", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"ask":                    metadata.NumericField("Ask", "ask", true),
	"ask_size":               metadata.NumericField("AskSize", "ask_size", true),
	"bid":                    metadata.NumericField("Bid", "bid", true),
	"bid_size":               metadata.NumericField("BidSize", "bid_size", true),
	"data":                   metadata.JSONField("Data", "data"),
	"event_time":             metadata.TimeField("EventTime", "event_time"),
	"exchange_code":          metadata.StringField("ExchangeCode", "exchange_code", ""),
	"instrument_id":          metadata.StringField("InstrumentID", "instrument_id", ""),
	"last_price":             metadata.NumericField("LastPrice", "last_price", false),
	"provider":               metadata.StringField("Provider", "provider", ""),
	"provider_instrument_id": metadata.StringField("ProviderInstrumentID", "provider_instrument_id", ""),
	"provider_payload":       metadata.JSONField("ProviderPayload", "provider_payload"),
	"received_at":            metadata.NullableTimeField("ReceivedAt", "received_at"),
	"status":                 metadata.StringField("Status", "status", ""),
	"symbol":                 metadata.StringField("Symbol", "symbol", ""),
	"volume":                 metadata.NumericField("Volume", "volume", true),
	"created_by":             metadata.TextField("CreatedBy", "created_by"),
	"updated_by":             metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
