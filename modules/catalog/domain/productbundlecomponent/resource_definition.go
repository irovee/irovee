package productbundlecomponent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_bundle_components"

var ResourceDefinition = metadata.BaseResource("ProductBundleComponent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"bundle_version_id":            metadata.UUIDField("BundleVersionID", "bundle_version_id", false),
	"component_number":             metadata.IntField("ComponentNumber", "component_number", ""),
	"component_variant_version_id": metadata.UUIDField("ComponentVariantVersionID", "component_variant_version_id", false),
	"maximum_quantity":             metadata.NumericField("MaximumQuantity", "maximum_quantity", true),
	"minimum_quantity":             metadata.NumericField("MinimumQuantity", "minimum_quantity", true),
	"optional":                     metadata.BoolField("Optional", "optional", "false"),
	"price_allocation_weight":      metadata.NumericField("PriceAllocationWeight", "price_allocation_weight", false),
	"quantity":                     metadata.NumericField("Quantity", "quantity", false),
	"unit_code":                    metadata.NullableStringField("UnitCode", "unit_code"),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
