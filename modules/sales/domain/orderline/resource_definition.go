package orderline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_lines"

var ResourceDefinition = metadata.BaseResource("OrderLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"order_id":           metadata.UUIDField("OrderID", "order_id", false),
	"source_line_id":     metadata.UUIDField("SourceLineID", "source_line_id", false),
	"line_number":        metadata.IntField("LineNumber", "line_number", ""),
	"product_id":         metadata.UUIDField("ProductID", "product_id", false),
	"product_version_id": metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"variant_id":         metadata.UUIDField("VariantID", "variant_id", false),
	"variant_version_id": metadata.UUIDField("VariantVersionID", "variant_version_id", false),
	"title":              metadata.StringField("Title", "title", ""),
	"sku":                metadata.StringField("Sku", "sku", ""),
	"price_snapshot_id":  metadata.UUIDField("PriceSnapshotID", "price_snapshot_id", false),
	"price_digest":       metadata.StringField("PriceDigest", "price_digest", ""),
	"tax_category_ref":   metadata.StringField("TaxCategoryRef", "tax_category_ref", ""),
	"quantity":           metadata.BigIntField("Quantity", "quantity", false),
	"unit_price_minor":   metadata.BigIntField("UnitPriceMinor", "unit_price_minor", false),
	"discount_minor":     metadata.BigIntField("DiscountMinor", "discount_minor", false),
	"tax_minor":          metadata.BigIntField("TaxMinor", "tax_minor", false),
	"line_total_minor":   metadata.BigIntField("LineTotalMinor", "line_total_minor", false),
	"fulfilled_quantity": metadata.BigIntField("FulfilledQuantity", "fulfilled_quantity", false),
	"version":            metadata.BigIntField("Version", "version", false),
})
