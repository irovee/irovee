package accountingexport

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "accounting_exports"

var ResourceDefinition = metadata.BaseResource("AccountingExport", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"export_number":           metadata.StringField("ExportNumber", "export_number", ""),
	"source_type":             metadata.StringField("SourceType", "source_type", ""),
	"source_id":               metadata.UUIDField("SourceID", "source_id", false),
	"source_version":          metadata.BigIntField("SourceVersion", "source_version", false),
	"currency_code":           metadata.StringField("CurrencyCode", "currency_code", ""),
	"debit_total":             metadata.NumericField("DebitTotal", "debit_total", false),
	"credit_total":            metadata.NumericField("CreditTotal", "credit_total", false),
	"export_digest":           metadata.StringField("ExportDigest", "export_digest", ""),
	"accounting_document_ref": metadata.NullableStringField("AccountingDocumentRef", "accounting_document_ref"),
	"published_at":            metadata.NullableTimeField("PublishedAt", "published_at"),
	"status":                  metadata.EnumField("Status", "status", []string{"draft", "published", "acknowledged", "rejected", "reversed"}),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":          metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":          metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
