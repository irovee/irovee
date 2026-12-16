package rulebreache

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "rule_breaches"

var ResourceDefinition = metadata.BaseResource("RuleBreache", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"data":            metadata.JSONField("Data", "data"),
	"status":          metadata.EnumField("Status", "status", []string{"open", "reviewing", "resolved", "ignored"}),
	"created_by":      metadata.TextField("CreatedBy", "created_by"),
	"updated_by":      metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":      metadata.StringField("AccountID", "account_id", ""),
	"action":          metadata.EnumField("Action", "action", []string{"warn", "block", "halt", "kill_switch", "reduce_only"}),
	"breach_type":     metadata.EnumField("BreachType", "breach_type", []string{"max_loss", "max_drawdown", "max_order_value", "max_position_value", "max_exposure", "max_daily_trades", "max_daily_loss", "kill_switch", "custom"}),
	"detected_at":     metadata.TimeField("DetectedAt", "detected_at"),
	"excess_value":    metadata.NumericField("ExcessValue", "excess_value", true),
	"observed_value":  metadata.NumericField("ObservedValue", "observed_value", false),
	"order_id":        metadata.NullableStringField("OrderID", "order_id"),
	"resolved_at":     metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"review_note":     metadata.NullableStringField("ReviewNote", "review_note"),
	"reviewed_by":     metadata.NullableStringField("ReviewedBy", "reviewed_by"),
	"risk_limit_id":   metadata.StringField("RiskLimitID", "risk_limit_id", ""),
	"severity":        metadata.EnumField("Severity", "severity", []string{"info", "warning", "critical"}),
	"strategy_id":     metadata.NullableStringField("StrategyID", "strategy_id"),
	"strategy_run_id": metadata.NullableStringField("StrategyRunID", "strategy_run_id"),
	"threshold_value": metadata.NumericField("ThresholdValue", "threshold_value", false),
})
