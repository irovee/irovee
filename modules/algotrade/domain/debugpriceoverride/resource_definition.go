package debugpriceoverride

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "debug_price_overrides"

var ResourceDefinition = metadata.BaseResource("DebugPriceOverride", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"data":             metadata.JSONField("Data", "data"),
	"status":           metadata.EnumField("Status", "status", []string{"active", "expired", "canceled"}),
	"created_by":       metadata.TextField("CreatedBy", "created_by"),
	"updated_by":       metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"ask":              metadata.NumericField("Ask", "ask", true),
	"bid":              metadata.NumericField("Bid", "bid", true),
	"debug_session_id": metadata.StringField("DebugSessionID", "debug_session_id", ""),
	"effective_at":     metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"expires_at":       metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"instrument_id":    metadata.StringField("InstrumentID", "instrument_id", ""),
	"last":             metadata.NumericField("Last", "last", true),
	"reason":           metadata.NullableStringField("Reason", "reason"),
	"spread":           metadata.NumericField("Spread", "spread", true),
	"strategy_run_id":  metadata.NullableStringField("StrategyRunID", "strategy_run_id"),
})
