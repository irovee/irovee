package inventoryitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "inventory_items"

var ResourceDefinition = metadata.BaseResource("InventoryItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"store_id":               metadata.StringField("StoreID", "store_id", ""),
	"sku":                    metadata.NullableStringField("Sku", "sku"),
	"tracked":                metadata.BoolField("Tracked", "tracked", "true"),
	"cost_cents":             metadata.BigIntField("CostCents", "cost_cents", false),
	"country_code_of_origin": metadata.NullableStringField("CountryCodeOfOrigin", "country_code_of_origin"),
	"harmonized_system_code": metadata.NullableStringField("HarmonizedSystemCode", "harmonized_system_code"),
	"requires_shipping":      metadata.BoolField("RequiresShipping", "requires_shipping", "true"),
	"created_by":             metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":             metadata.NullableStringField("UpdatedBy", "updated_by"),
})
