package position

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "positions"

var ResourceDefinition = metadata.BaseResource("Position", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"data":              metadata.JSONField("Data", "data"),
	"status":            metadata.EnumField("Status", "status", []string{"open", "closed", "reconciling"}),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":        metadata.NullableStringField("AccountID", "account_id"),
	"avg_entry_price":   metadata.NumericField("AvgEntryPrice", "avg_entry_price", false),
	"broker_account_id": metadata.NullableStringField("BrokerAccountID", "broker_account_id"),
	"closed_at":         metadata.NullableTimeField("ClosedAt", "closed_at"),
	"instrument_id":     metadata.StringField("InstrumentID", "instrument_id", ""),
	"last_trade_id":     metadata.NullableStringField("LastTradeID", "last_trade_id"),
	"mark_price":        metadata.NumericField("MarkPrice", "mark_price", true),
	"opened_at":         metadata.NullableTimeField("OpenedAt", "opened_at"),
	"quantity":          metadata.NumericField("Quantity", "quantity", false),
	"realized_pnl":      metadata.NumericField("RealizedPnl", "realized_pnl", false),
	"side":              metadata.EnumField("Side", "side", []string{"long", "short", "flat"}),
	"strategy_id":       metadata.NullableStringField("StrategyID", "strategy_id"),
	"strategy_leg_id":   metadata.NullableStringField("StrategyLegID", "strategy_leg_id"),
	"strategy_run_id":   metadata.NullableStringField("StrategyRunID", "strategy_run_id"),
	"unrealized_pnl":    metadata.NumericField("UnrealizedPnl", "unrealized_pnl", false),
})
