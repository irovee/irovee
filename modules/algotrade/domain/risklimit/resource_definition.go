package risklimit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "risk_limits"

var ResourceDefinition = metadata.BaseResource("RiskLimit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"data":            metadata.JSONField("Data", "data"),
	"status":          metadata.EnumField("Status", "status", []string{"active", "paused", "archived"}),
	"created_by":      metadata.TextField("CreatedBy", "created_by"),
	"updated_by":      metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":      metadata.StringField("AccountID", "account_id", ""),
	"action":          metadata.EnumField("Action", "action", []string{"warn", "block", "halt", "kill_switch", "reduce_only"}),
	"active_from":     metadata.NullableTimeField("ActiveFrom", "active_from"),
	"active_to":       metadata.NullableTimeField("ActiveTo", "active_to"),
	"limit_type":      metadata.EnumField("LimitType", "limit_type", []string{"max_loss", "max_drawdown", "max_order_value", "max_position_value", "max_exposure", "max_daily_trades", "max_daily_loss", "kill_switch", "custom"}),
	"priority":        metadata.IntField("Priority", "priority", "100"),
	"review_required": metadata.BoolField("ReviewRequired", "review_required", "false"),
	"review_status":   metadata.EnumField("ReviewStatus", "review_status", []string{"not_required", "pending", "approved", "rejected"}),
	"scope":           metadata.EnumField("Scope", "scope", []string{"global", "account", "strategy", "run", "portfolio"}),
	"strategy_id":     metadata.NullableStringField("StrategyID", "strategy_id"),
	"strategy_run_id": metadata.NullableStringField("StrategyRunID", "strategy_run_id"),
	"threshold_unit":  metadata.EnumField("ThresholdUnit", "threshold_unit", []string{"amount", "percent", "count", "boolean"}),
	"threshold_value": metadata.NumericField("ThresholdValue", "threshold_value", false),
})
