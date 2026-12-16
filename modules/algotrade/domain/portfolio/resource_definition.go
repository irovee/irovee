package portfolio

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portfolios"

var ResourceDefinition = metadata.BaseResource("Portfolio", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"data":             metadata.JSONField("Data", "data"),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "active", "paused", "archived"}),
	"created_by":       metadata.TextField("CreatedBy", "created_by"),
	"updated_by":       metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":       metadata.StringField("AccountID", "account_id", ""),
	"base_currency":    metadata.StringField("BaseCurrency", "base_currency", ""),
	"current_exposure": metadata.NumericField("CurrentExposure", "current_exposure", false),
	"description":      metadata.NullableStringField("Description", "description"),
	"last_snapshot_at": metadata.NullableTimeField("LastSnapshotAt", "last_snapshot_at"),
	"max_exposure":     metadata.NumericField("MaxExposure", "max_exposure", false),
	"name":             metadata.StringField("Name", "name", ""),
	"realized_pnl":     metadata.NumericField("RealizedPnl", "realized_pnl", false),
	"target_capital":   metadata.NumericField("TargetCapital", "target_capital", false),
	"unrealized_pnl":   metadata.NumericField("UnrealizedPnl", "unrealized_pnl", false),
})
