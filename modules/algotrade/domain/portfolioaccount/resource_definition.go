package portfolioaccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portfolio_accounts"

var ResourceDefinition = metadata.BaseResource("PortfolioAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"data":              metadata.JSONField("Data", "data"),
	"status":            metadata.EnumField("Status", "status", []string{"active", "paused", "removed"}),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"account_id":        metadata.StringField("AccountID", "account_id", ""),
	"allocation_pct":    metadata.NumericField("AllocationPct", "allocation_pct", false),
	"broker_account_id": metadata.NullableStringField("BrokerAccountID", "broker_account_id"),
	"capital_limit":     metadata.NumericField("CapitalLimit", "capital_limit", false),
	"current_exposure":  metadata.NumericField("CurrentExposure", "current_exposure", false),
	"portfolio_id":      metadata.StringField("PortfolioID", "portfolio_id", ""),
})
