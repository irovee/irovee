package portfolioallocationtarget

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portfolio_allocation_targets"

var ResourceDefinition = metadata.BaseResource("PortfolioAllocationTarget", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"data":              metadata.JSONField("Data", "data"),
	"status":            metadata.EnumField("Status", "status", []string{"active", "paused", "archived"}),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":        metadata.NullableStringField("AccountID", "account_id"),
	"effective_from":    metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":      metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"instrument_id":     metadata.NullableStringField("InstrumentID", "instrument_id"),
	"max_allocation":    metadata.NumericField("MaxAllocation", "max_allocation", false),
	"min_allocation":    metadata.NumericField("MinAllocation", "min_allocation", false),
	"portfolio_id":      metadata.StringField("PortfolioID", "portfolio_id", ""),
	"strategy_id":       metadata.NullableStringField("StrategyID", "strategy_id"),
	"target_allocation": metadata.NumericField("TargetAllocation", "target_allocation", false),
	"target_exposure":   metadata.NumericField("TargetExposure", "target_exposure", false),
	"target_type":       metadata.EnumField("TargetType", "target_type", []string{"account", "strategy", "instrument", "cash"}),
})
