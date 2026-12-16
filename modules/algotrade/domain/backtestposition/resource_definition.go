package backtestposition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "backtest_positions"

var ResourceDefinition = metadata.BaseResource("BacktestPosition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"data":                metadata.JSONField("Data", "data"),
	"status":              metadata.EnumField("Status", "status", []string{"open", "closed"}),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"avg_entry_price":     metadata.NumericField("AvgEntryPrice", "avg_entry_price", false),
	"backtest_run_id":     metadata.StringField("BacktestRunID", "backtest_run_id", ""),
	"closed_at":           metadata.NullableTimeField("ClosedAt", "closed_at"),
	"exit_price":          metadata.NumericField("ExitPrice", "exit_price", true),
	"instrument_id":       metadata.StringField("InstrumentID", "instrument_id", ""),
	"opened_at":           metadata.NullableTimeField("OpenedAt", "opened_at"),
	"quantity":            metadata.NumericField("Quantity", "quantity", false),
	"realized_pnl":        metadata.NumericField("RealizedPnl", "realized_pnl", false),
	"side":                metadata.EnumField("Side", "side", []string{"long", "short", "flat"}),
	"strategy_id":         metadata.StringField("StrategyID", "strategy_id", ""),
	"strategy_leg_id":     metadata.NullableStringField("StrategyLegID", "strategy_leg_id"),
	"strategy_version_id": metadata.StringField("StrategyVersionID", "strategy_version_id", ""),
	"unrealized_pnl":      metadata.NumericField("UnrealizedPnl", "unrealized_pnl", false),
})
