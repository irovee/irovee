package portfolioholding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "portfolio_holdings"

var ResourceDefinition = metadata.BaseResource("PortfolioHolding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"investment_id":      metadata.StringField("InvestmentID", "investment_id", ""),
	"symbol":             metadata.StringField("Symbol", "symbol", ""),
	"asset_type":         metadata.StringField("AssetType", "asset_type", ""),
	"quantity":           metadata.NumericField("Quantity", "quantity", false),
	"avg_cost_cents":     metadata.BigIntField("AvgCostCents", "avg_cost_cents", false),
	"market_price_cents": metadata.BigIntField("MarketPriceCents", "market_price_cents", false),
	"market_value_cents": metadata.BigIntField("MarketValueCents", "market_value_cents", false),
	"as_of":              metadata.StringField("AsOf", "as_of", ""),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
})
