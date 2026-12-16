package candle

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "candles"

var ResourceDefinition = metadata.BaseResource("Candle", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"close":                  metadata.NumericField("Close", "close", false),
	"data":                   metadata.JSONField("Data", "data"),
	"end_time":               metadata.TimeField("EndTime", "end_time"),
	"exchange_code":          metadata.StringField("ExchangeCode", "exchange_code", ""),
	"high":                   metadata.NumericField("High", "high", false),
	"instrument_id":          metadata.StringField("InstrumentID", "instrument_id", ""),
	"low":                    metadata.NumericField("Low", "low", false),
	"open":                   metadata.NumericField("Open", "open", false),
	"provider":               metadata.StringField("Provider", "provider", ""),
	"provider_instrument_id": metadata.StringField("ProviderInstrumentID", "provider_instrument_id", ""),
	"provider_payload":       metadata.JSONField("ProviderPayload", "provider_payload"),
	"start_time":             metadata.TimeField("StartTime", "start_time"),
	"status":                 metadata.StringField("Status", "status", ""),
	"symbol":                 metadata.StringField("Symbol", "symbol", ""),
	"timeframe":              metadata.EnumField("Timeframe", "timeframe", []string{"1m", "3m", "5m", "15m", "30m", "1h", "1d", "1w"}),
	"turnover":               metadata.NumericField("Turnover", "turnover", true),
	"volume":                 metadata.NumericField("Volume", "volume", true),
	"created_by":             metadata.TextField("CreatedBy", "created_by"),
	"updated_by":             metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"price_basis":            metadata.StringField("PriceBasis", "price_basis", ""),
})
