package quoteline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quote_lines"

var ResourceDefinition = metadata.BaseResource("QuoteLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"quote_id":         metadata.UUIDField("QuoteID", "quote_id", false),
	"line_number":      metadata.IntField("LineNumber", "line_number", ""),
	"product_ref":      metadata.StringField("ProductRef", "product_ref", ""),
	"description":      metadata.TextField("Description", "description"),
	"quantity":         metadata.NumericField("Quantity", "quantity", false),
	"unit_price":       metadata.NumericField("UnitPrice", "unit_price", false),
	"tax_decision_ref": metadata.NullableStringField("TaxDecisionRef", "tax_decision_ref"),
	"line_total":       metadata.NumericField("LineTotal", "line_total", false),
})
