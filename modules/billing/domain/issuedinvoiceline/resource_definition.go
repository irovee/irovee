package issuedinvoiceline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "issued_invoice_lines"

var ResourceDefinition = metadata.BaseResource("IssuedInvoiceLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"calculation_id":   metadata.UUIDField("CalculationID", "calculation_id", false),
	"checksum":         metadata.StringField("Checksum", "checksum", ""),
	"invoice_id":       metadata.UUIDField("InvoiceID", "invoice_id", false),
	"line_no":          metadata.IntField("LineNo", "line_no", "1"),
	"line_snapshot":    metadata.JSONField("LineSnapshot", "line_snapshot"),
	"source_hash":      metadata.StringField("SourceHash", "source_hash", ""),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"position":         metadata.NullableIntField("Position", "position"),
	"product_id":       metadata.NullableStringField("ProductID", "product_id"),
	"sku":              metadata.NullableStringField("Sku", "sku"),
	"description":      metadata.TextField("Description", "description"),
	"quantity":         metadata.BigIntField("Quantity", "quantity", true),
	"unit_price_cents": metadata.BigIntField("UnitPriceCents", "unit_price_cents", true),
	"tax_cents":        metadata.BigIntField("TaxCents", "tax_cents", true),
	"discount_cents":   metadata.BigIntField("DiscountCents", "discount_cents", true),
	"line_total_cents": metadata.BigIntField("LineTotalCents", "line_total_cents", true),
})
