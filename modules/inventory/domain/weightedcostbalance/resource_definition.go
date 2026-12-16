package weightedcostbalance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "weighted_cost_balances"

var ResourceDefinition = metadata.BaseResource("WeightedCostBalance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"item_binding_id":       metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"cost_group_id":         metadata.UUIDField("CostGroupID", "cost_group_id", true),
	"currency_code":         metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":     metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"quantity":              metadata.NumericField("Quantity", "quantity", false),
	"carrying_amount_minor": metadata.BigIntField("CarryingAmountMinor", "carrying_amount_minor", false),
	"version":               metadata.BigIntField("Version", "version", false),
})
