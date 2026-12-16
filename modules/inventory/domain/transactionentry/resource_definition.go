package transactionentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transaction_entries"

var ResourceDefinition = metadata.BaseResource("TransactionEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"transaction_id":           metadata.UUIDField("TransactionID", "transaction_id", false),
	"entry_sequence":           metadata.IntField("EntrySequence", "entry_sequence", ""),
	"stock_identity_id":        metadata.UUIDField("StockIdentityID", "stock_identity_id", false),
	"bucket_id":                metadata.UUIDField("BucketID", "bucket_id", false),
	"quantity_delta":           metadata.NumericField("QuantityDelta", "quantity_delta", false),
	"base_uom_id":              metadata.UUIDField("BaseUomID", "base_uom_id", false),
	"secondary_quantity_delta": metadata.NumericField("SecondaryQuantityDelta", "secondary_quantity_delta", false),
	"secondary_uom_id":         metadata.UUIDField("SecondaryUomID", "secondary_uom_id", true),
	"unit_cost":                metadata.NumericField("UnitCost", "unit_cost", true),
	"value_delta":              metadata.NumericField("ValueDelta", "value_delta", true),
	"currency_code":            metadata.NullableStringField("CurrencyCode", "currency_code"),
	"valuation_layer_id":       metadata.UUIDField("ValuationLayerID", "valuation_layer_id", true),
	"entry_role":               metadata.EnumField("EntryRole", "entry_role", []string{"debit", "credit"}),
})
