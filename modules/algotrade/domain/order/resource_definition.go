package order

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "orders"

var ResourceDefinition = metadata.BaseResource("Order", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"data":              metadata.JSONField("Data", "data"),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "pending", "submitted", "open", "partially_filled", "filled", "canceled", "expired", "rejected", "failed"}),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":        metadata.NullableStringField("AccountID", "account_id"),
	"avg_fill_price":    metadata.NumericField("AvgFillPrice", "avg_fill_price", true),
	"broker_account_id": metadata.NullableStringField("BrokerAccountID", "broker_account_id"),
	"broker_order_id":   metadata.NullableStringField("BrokerOrderID", "broker_order_id"),
	"client_order_id":   metadata.NullableStringField("ClientOrderID", "client_order_id"),
	"filled_at":         metadata.NullableTimeField("FilledAt", "filled_at"),
	"filled_quantity":   metadata.NumericField("FilledQuantity", "filled_quantity", false),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"instrument_id":     metadata.StringField("InstrumentID", "instrument_id", ""),
	"order_type":        metadata.EnumField("OrderType", "order_type", []string{"market", "limit", "stop", "stop_limit"}),
	"price":             metadata.NumericField("Price", "price", true),
	"quantity":          metadata.NumericField("Quantity", "quantity", false),
	"side":              metadata.EnumField("Side", "side", []string{"buy", "sell"}),
	"strategy_id":       metadata.StringField("StrategyID", "strategy_id", ""),
	"strategy_leg_id":   metadata.NullableStringField("StrategyLegID", "strategy_leg_id"),
	"strategy_run_id":   metadata.StringField("StrategyRunID", "strategy_run_id", ""),
	"submitted_at":      metadata.NullableTimeField("SubmittedAt", "submitted_at"),
})
