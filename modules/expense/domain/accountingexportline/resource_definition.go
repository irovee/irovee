package accountingexportline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "accounting_export_lines"

var ResourceDefinition = metadata.BaseResource("AccountingExportLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"accounting_export_id":  metadata.UUIDField("AccountingExportID", "accounting_export_id", false),
	"line_number":           metadata.IntField("LineNumber", "line_number", ""),
	"account_ref":           metadata.StringField("AccountRef", "account_ref", ""),
	"dimension_json":        metadata.JSONField("DimensionJson", "dimension_json"),
	"debit_amount":          metadata.NumericField("DebitAmount", "debit_amount", false),
	"credit_amount":         metadata.NumericField("CreditAmount", "credit_amount", false),
	"tax_determination_ref": metadata.NullableStringField("TaxDeterminationRef", "tax_determination_ref"),
	"source_line_id":        metadata.UUIDField("SourceLineID", "source_line_id", true),
	"line_digest":           metadata.StringField("LineDigest", "line_digest", ""),
	"created_by_ref":        metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
