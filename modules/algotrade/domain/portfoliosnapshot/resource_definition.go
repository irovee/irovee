package portfoliosnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portfolio_snapshots"

var ResourceDefinition = metadata.BaseResource("PortfolioSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"data":              metadata.JSONField("Data", "data"),
	"status":            metadata.StringField("Status", "status", ""),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":        metadata.NullableStringField("AccountID", "account_id"),
	"actual_allocation": metadata.NumericField("ActualAllocation", "actual_allocation", true),
	"allocation_drift":  metadata.NumericField("AllocationDrift", "allocation_drift", true),
	"cash_value":        metadata.NumericField("CashValue", "cash_value", false),
	"gross_exposure":    metadata.NumericField("GrossExposure", "gross_exposure", false),
	"net_exposure":      metadata.NumericField("NetExposure", "net_exposure", false),
	"portfolio_id":      metadata.StringField("PortfolioID", "portfolio_id", ""),
	"position_count":    metadata.IntField("PositionCount", "position_count", "0"),
	"realized_pnl":      metadata.NumericField("RealizedPnl", "realized_pnl", false),
	"snapshot_at":       metadata.TimeField("SnapshotAt", "snapshot_at"),
	"snapshot_date":     metadata.TimeField("SnapshotDate", "snapshot_date"),
	"strategy_id":       metadata.NullableStringField("StrategyID", "strategy_id"),
	"target_allocation": metadata.NumericField("TargetAllocation", "target_allocation", true),
	"total_value":       metadata.NumericField("TotalValue", "total_value", false),
	"unrealized_pnl":    metadata.NumericField("UnrealizedPnl", "unrealized_pnl", false),
})
