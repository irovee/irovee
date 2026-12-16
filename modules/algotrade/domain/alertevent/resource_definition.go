package alertevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "alert_events"

var ResourceDefinition = metadata.BaseResource("AlertEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"data":            metadata.JSONField("Data", "data"),
	"status":          metadata.EnumField("Status", "status", []string{"created", "queued", "delivered", "failed", "acknowledged"}),
	"created_by":      metadata.TextField("CreatedBy", "created_by"),
	"updated_by":      metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":      metadata.NullableStringField("AccountID", "account_id"),
	"acknowledged_at": metadata.NullableTimeField("AcknowledgedAt", "acknowledged_at"),
	"alert_rule_id":   metadata.NullableStringField("AlertRuleID", "alert_rule_id"),
	"event_type":      metadata.EnumField("EventType", "event_type", []string{"order_submitted", "order_filled", "order_rejected", "position_opened", "position_closed", "risk_breached", "strategy_halted", "backtest_completed", "broker_disconnected", "kill_switch_triggered"}),
	"message":         metadata.StringField("Message", "message", ""),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
	"severity":        metadata.EnumField("Severity", "severity", []string{"info", "warning", "critical"}),
	"source_id":       metadata.NullableStringField("SourceID", "source_id"),
	"source_type":     metadata.NullableStringField("SourceType", "source_type"),
	"strategy_id":     metadata.NullableStringField("StrategyID", "strategy_id"),
	"strategy_run_id": metadata.NullableStringField("StrategyRunID", "strategy_run_id"),
	"title":           metadata.StringField("Title", "title", ""),
})
