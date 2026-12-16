package orderbooksnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "orderbook_snapshots"

var ResourceDefinition = metadata.BaseResource("OrderbookSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"asks":                   metadata.JSONField("Asks", "asks"),
	"best_ask":               metadata.NumericField("BestAsk", "best_ask", true),
	"best_bid":               metadata.NumericField("BestBid", "best_bid", true),
	"bids":                   metadata.JSONField("Bids", "bids"),
	"data":                   metadata.JSONField("Data", "data"),
	"depth":                  metadata.IntField("Depth", "depth", "0"),
	"event_time":             metadata.TimeField("EventTime", "event_time"),
	"exchange_code":          metadata.StringField("ExchangeCode", "exchange_code", ""),
	"instrument_id":          metadata.StringField("InstrumentID", "instrument_id", ""),
	"provider":               metadata.StringField("Provider", "provider", ""),
	"provider_instrument_id": metadata.StringField("ProviderInstrumentID", "provider_instrument_id", ""),
	"provider_payload":       metadata.JSONField("ProviderPayload", "provider_payload"),
	"received_at":            metadata.NullableTimeField("ReceivedAt", "received_at"),
	"status":                 metadata.StringField("Status", "status", ""),
	"symbol":                 metadata.StringField("Symbol", "symbol", ""),
	"created_by":             metadata.TextField("CreatedBy", "created_by"),
	"updated_by":             metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
