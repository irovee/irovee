package item

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "items"

var ResourceDefinition = metadata.BaseResource("Item", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"cost_cents":             metadata.BigIntField("CostCents", "cost_cents", false),
	"country_code_of_origin": metadata.NullableStringField("CountryCodeOfOrigin", "country_code_of_origin"),
	"harmonized_system_code": metadata.NullableStringField("HarmonizedSystemCode", "harmonized_system_code"),
	"requires_shipping":      metadata.BoolField("RequiresShipping", "requires_shipping", "true"),
	"sku":                    metadata.NullableStringField("Sku", "sku"),
	"store_id":               metadata.StringField("StoreID", "store_id", ""),
	"tracked":                metadata.BoolField("Tracked", "tracked", "true"),
	"created_by":             metadata.TextField("CreatedBy", "created_by"),
	"updated_by":             metadata.TextField("UpdatedBy", "updated_by"),
})
