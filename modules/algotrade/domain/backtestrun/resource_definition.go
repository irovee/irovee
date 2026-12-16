package backtestrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "backtest_runs"

var ResourceDefinition = metadata.BaseResource("BacktestRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"data":                metadata.JSONField("Data", "data"),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "queued", "running", "completed", "failed", "canceled"}),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"assumptions":         metadata.JSONField("Assumptions", "assumptions"),
	"brokerage_bps":       metadata.NumericField("BrokerageBps", "brokerage_bps", false),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
	"date_from":           metadata.TimeField("DateFrom", "date_from"),
	"date_to":             metadata.TimeField("DateTo", "date_to"),
	"error_code":          metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":       metadata.NullableStringField("ErrorMessage", "error_message"),
	"initial_capital":     metadata.NumericField("InitialCapital", "initial_capital", false),
	"slippage_bps":        metadata.NumericField("SlippageBps", "slippage_bps", false),
	"started_at":          metadata.NullableTimeField("StartedAt", "started_at"),
	"strategy_id":         metadata.StringField("StrategyID", "strategy_id", ""),
	"strategy_version_id": metadata.StringField("StrategyVersionID", "strategy_version_id", ""),
})
