package trade

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trades"

var ResourceDefinition = metadata.BaseResource("Trade", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"data":                metadata.JSONField("Data", "data"),
	"status":              metadata.StringField("Status", "status", ""),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":          metadata.NullableStringField("AccountID", "account_id"),
	"broker_account_id":   metadata.NullableStringField("BrokerAccountID", "broker_account_id"),
	"broker_trade_id":     metadata.NullableStringField("BrokerTradeID", "broker_trade_id"),
	"executed_at":         metadata.TimeField("ExecutedAt", "executed_at"),
	"fees":                metadata.NumericField("Fees", "fees", false),
	"instrument_id":       metadata.StringField("InstrumentID", "instrument_id", ""),
	"liquidity":           metadata.EnumField("Liquidity", "liquidity", []string{"maker", "taker", "unknown"}),
	"notional":            metadata.NumericField("Notional", "notional", false),
	"order_id":            metadata.StringField("OrderID", "order_id", ""),
	"position_effect":     metadata.EnumField("PositionEffect", "position_effect", []string{"open", "close", "increase", "decrease", "unknown"}),
	"price":               metadata.NumericField("Price", "price", false),
	"provider_payload_id": metadata.NullableStringField("ProviderPayloadID", "provider_payload_id"),
	"quantity":            metadata.NumericField("Quantity", "quantity", false),
	"settlement_status":   metadata.EnumField("SettlementStatus", "settlement_status", []string{"pending", "settled", "failed"}),
	"side":                metadata.EnumField("Side", "side", []string{"buy", "sell"}),
	"strategy_id":         metadata.StringField("StrategyID", "strategy_id", ""),
	"strategy_leg_id":     metadata.NullableStringField("StrategyLegID", "strategy_leg_id"),
	"strategy_run_id":     metadata.StringField("StrategyRunID", "strategy_run_id", ""),
})
