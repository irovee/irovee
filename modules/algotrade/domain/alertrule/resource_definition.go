package alertrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "alert_rules"

var ResourceDefinition = metadata.BaseResource("AlertRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                       metadata.LegacyTenantField(false),
	"data":                            metadata.JSONField("Data", "data"),
	"status":                          metadata.EnumField("Status", "status", []string{"active", "paused", "archived"}),
	"created_by":                      metadata.TextField("CreatedBy", "created_by"),
	"updated_by":                      metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":                      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":                      metadata.NullableStringField("AccountID", "account_id"),
	"channel":                         metadata.EnumField("Channel", "channel", []string{"push", "email", "sms", "telegram", "whatsapp"}),
	"destination":                     metadata.StringField("Destination", "destination", ""),
	"destination_verification_status": metadata.EnumField("DestinationVerificationStatus", "destination_verification_status", []string{"pending", "verified", "failed"}),
	"destination_verified":            metadata.BoolField("DestinationVerified", "destination_verified", "false"),
	"event_type":                      metadata.EnumField("EventType", "event_type", []string{"order_submitted", "order_filled", "order_rejected", "position_opened", "position_closed", "risk_breached", "strategy_halted", "backtest_completed", "broker_disconnected", "kill_switch_triggered"}),
	"filters":                         metadata.JSONField("Filters", "filters"),
	"last_triggered_at":               metadata.NullableTimeField("LastTriggeredAt", "last_triggered_at"),
	"name":                            metadata.StringField("Name", "name", ""),
	"strategy_id":                     metadata.NullableStringField("StrategyID", "strategy_id"),
	"user_id":                         metadata.NullableStringField("UserID", "user_id"),
})
