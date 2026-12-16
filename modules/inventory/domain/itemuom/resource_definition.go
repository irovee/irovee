package itemuom

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "item_uoms"

var ResourceDefinition = metadata.BaseResource("ItemUom", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"item_binding_id":        metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"catalog_uom_id":         metadata.UUIDField("CatalogUomID", "catalog_uom_id", false),
	"conversion_numerator":   metadata.NumericField("ConversionNumerator", "conversion_numerator", false),
	"conversion_denominator": metadata.NumericField("ConversionDenominator", "conversion_denominator", false),
	"rounding_mode":          metadata.TextField("RoundingMode", "rounding_mode"),
	"quantity_scale":         metadata.IntField("QuantityScale", "quantity_scale", "9"),
	"is_stock_uom":           metadata.BoolField("IsStockUom", "is_stock_uom", "false"),
	"is_issue_uom":           metadata.BoolField("IsIssueUom", "is_issue_uom", "false"),
	"is_receipt_uom":         metadata.BoolField("IsReceiptUom", "is_receipt_uom", "false"),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":                 metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
})
