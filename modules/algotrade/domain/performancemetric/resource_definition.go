package performancemetric

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "performance_metrics"

var ResourceDefinition = metadata.BaseResource("PerformanceMetric", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"data":                metadata.JSONField("Data", "data"),
	"status":              metadata.StringField("Status", "status", ""),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":          metadata.NullableStringField("AccountID", "account_id"),
	"backtest_run_id":     metadata.StringField("BacktestRunID", "backtest_run_id", ""),
	"losing_trades":       metadata.IntField("LosingTrades", "losing_trades", "0"),
	"max_drawdown":        metadata.NumericField("MaxDrawdown", "max_drawdown", false),
	"metric_date":         metadata.NullableTimeField("MetricDate", "metric_date"),
	"metric_type":         metadata.EnumField("MetricType", "metric_type", []string{"summary", "daily", "monthly"}),
	"realized_pnl":        metadata.NumericField("RealizedPnl", "realized_pnl", false),
	"sharpe":              metadata.NumericField("Sharpe", "sharpe", true),
	"strategy_id":         metadata.StringField("StrategyID", "strategy_id", ""),
	"strategy_version_id": metadata.StringField("StrategyVersionID", "strategy_version_id", ""),
	"total_pnl":           metadata.NumericField("TotalPnl", "total_pnl", false),
	"trade_count":         metadata.IntField("TradeCount", "trade_count", "0"),
	"unrealized_pnl":      metadata.NumericField("UnrealizedPnl", "unrealized_pnl", false),
	"win_rate":            metadata.NumericField("WinRate", "win_rate", false),
	"winning_trades":      metadata.IntField("WinningTrades", "winning_trades", "0"),
})
