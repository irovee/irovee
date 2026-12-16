package backtesttrade

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "backtest_trades"

var ResourceDefinition = metadata.BaseResource("BacktestTrade", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"data":                metadata.JSONField("Data", "data"),
	"status":              metadata.StringField("Status", "status", ""),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"backtest_run_id":     metadata.StringField("BacktestRunID", "backtest_run_id", ""),
	"bar_time":            metadata.NullableTimeField("BarTime", "bar_time"),
	"executed_at":         metadata.TimeField("ExecutedAt", "executed_at"),
	"fees":                metadata.NumericField("Fees", "fees", false),
	"instrument_id":       metadata.StringField("InstrumentID", "instrument_id", ""),
	"notional":            metadata.NumericField("Notional", "notional", false),
	"price":               metadata.NumericField("Price", "price", false),
	"quantity":            metadata.NumericField("Quantity", "quantity", false),
	"realized_pnl":        metadata.NumericField("RealizedPnl", "realized_pnl", false),
	"side":                metadata.EnumField("Side", "side", []string{"buy", "sell"}),
	"slippage":            metadata.NumericField("Slippage", "slippage", false),
	"strategy_id":         metadata.StringField("StrategyID", "strategy_id", ""),
	"strategy_leg_id":     metadata.NullableStringField("StrategyLegID", "strategy_leg_id"),
	"strategy_version_id": metadata.StringField("StrategyVersionID", "strategy_version_id", ""),
})
