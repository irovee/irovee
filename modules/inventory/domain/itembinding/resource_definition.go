package itembinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "item_bindings"

var ResourceDefinition = metadata.BaseResource("ItemBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"catalog_item_id":           metadata.UUIDField("CatalogItemID", "catalog_item_id", false),
	"catalog_variant_id":        metadata.UUIDField("CatalogVariantID", "catalog_variant_id", false),
	"stock_code":                metadata.StringField("StockCode", "stock_code", ""),
	"base_uom_id":               metadata.UUIDField("BaseUomID", "base_uom_id", false),
	"tracking_mode":             metadata.EnumField("TrackingMode", "tracking_mode", []string{"none", "lot", "serial", "lot_serial"}),
	"fractional_allowed":        metadata.BoolField("FractionalAllowed", "fractional_allowed", "false"),
	"inventory_enabled":         metadata.BoolField("InventoryEnabled", "inventory_enabled", "true"),
	"negative_stock_policy":     metadata.EnumField("NegativeStockPolicy", "negative_stock_policy", []string{"disallow", "allow", "warn_only"}),
	"shelf_life_days":           metadata.NullableIntField("ShelfLifeDays", "shelf_life_days"),
	"minimum_receipt_life_days": metadata.NullableIntField("MinimumReceiptLifeDays", "minimum_receipt_life_days"),
	"minimum_ship_life_days":    metadata.NullableIntField("MinimumShipLifeDays", "minimum_ship_life_days"),
	"default_condition_code":    metadata.NullableStringField("DefaultConditionCode", "default_condition_code"),
	"status":                    metadata.EnumField("Status", "status", []string{"active", "inactive", "archived", "draft"}),
	"effective_from":            metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":              metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", true),
	"row_version":               metadata.BigIntField("RowVersion", "row_version", false),
})
