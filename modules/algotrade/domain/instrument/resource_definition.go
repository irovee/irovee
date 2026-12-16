package instrument

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "instruments"

var ResourceDefinition = metadata.BaseResource("Instrument", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"asset_class":            metadata.EnumField("AssetClass", "asset_class", []string{"equity", "option", "future", "crypto", "forex", "commodity", "prediction_market"}),
	"base_asset":             metadata.NullableStringField("BaseAsset", "base_asset"),
	"data":                   metadata.JSONField("Data", "data"),
	"exchange_code":          metadata.StringField("ExchangeCode", "exchange_code", ""),
	"exchange_id":            metadata.StringField("ExchangeID", "exchange_id", ""),
	"expiry":                 metadata.NullableTimeField("Expiry", "expiry"),
	"instrument_type":        metadata.NullableStringField("InstrumentType", "instrument_type"),
	"lot_size":               metadata.NumericField("LotSize", "lot_size", false),
	"metadata":               metadata.JSONField("Metadata", "metadata"),
	"name":                   metadata.StringField("Name", "name", ""),
	"option_type":            metadata.EnumField("OptionType", "option_type", []string{"call", "put"}),
	"provider":               metadata.StringField("Provider", "provider", ""),
	"provider_attributes":    metadata.JSONField("ProviderAttributes", "provider_attributes"),
	"provider_instrument_id": metadata.StringField("ProviderInstrumentID", "provider_instrument_id", ""),
	"quote_asset":            metadata.NullableStringField("QuoteAsset", "quote_asset"),
	"status":                 metadata.StringField("Status", "status", ""),
	"strike":                 metadata.NumericField("Strike", "strike", true),
	"symbol":                 metadata.StringField("Symbol", "symbol", ""),
	"tick_size":              metadata.NumericField("TickSize", "tick_size", false),
	"tradable":               metadata.BoolField("Tradable", "tradable", "true"),
	"trading_symbol":         metadata.StringField("TradingSymbol", "trading_symbol", ""),
	"created_by":             metadata.TextField("CreatedBy", "created_by"),
	"updated_by":             metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
