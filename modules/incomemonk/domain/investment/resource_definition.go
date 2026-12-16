package investment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "investments"

var ResourceDefinition = metadata.BaseResource("Investment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"name":               metadata.StringField("Name", "name", ""),
	"provider":           metadata.NullableStringField("Provider", "provider"),
	"investment_type":    metadata.StringField("InvestmentType", "investment_type", ""),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"market_value_cents": metadata.BigIntField("MarketValueCents", "market_value_cents", false),
	"cost_basis_cents":   metadata.BigIntField("CostBasisCents", "cost_basis_cents", false),
	"risk_profile":       metadata.StringField("RiskProfile", "risk_profile", ""),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
})
