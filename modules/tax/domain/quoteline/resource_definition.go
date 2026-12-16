package quoteline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quote_lines"

var ResourceDefinition = metadata.BaseResource("QuoteLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"quote_id":              metadata.UUIDField("QuoteID", "quote_id", false),
	"source_line_id":        metadata.UUIDField("SourceLineID", "source_line_id", false),
	"product_ref":           metadata.NullableStringField("ProductRef", "product_ref"),
	"tax_category_ref":      metadata.StringField("TaxCategoryRef", "tax_category_ref", ""),
	"line_kind":             metadata.EnumField("LineKind", "line_kind", []string{"merchandise", "shipping", "digital"}),
	"gross_amount_minor":    metadata.BigIntField("GrossAmountMinor", "gross_amount_minor", false),
	"discount_amount_minor": metadata.BigIntField("DiscountAmountMinor", "discount_amount_minor", false),
	"taxable_amount_minor":  metadata.BigIntField("TaxableAmountMinor", "taxable_amount_minor", false),
	"exempt_amount_minor":   metadata.BigIntField("ExemptAmountMinor", "exempt_amount_minor", false),
	"tax_amount_minor":      metadata.BigIntField("TaxAmountMinor", "tax_amount_minor", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
})
