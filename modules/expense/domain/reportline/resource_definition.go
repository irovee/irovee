package reportline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "report_lines"

var ResourceDefinition = metadata.BaseResource("ReportLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"report_id":              metadata.UUIDField("ReportID", "report_id", false),
	"line_number":            metadata.IntField("LineNumber", "line_number", ""),
	"expense_category_ref":   metadata.StringField("ExpenseCategoryRef", "expense_category_ref", ""),
	"transaction_date":       metadata.TimeField("TransactionDate", "transaction_date"),
	"merchant_name":          metadata.NullableStringField("MerchantName", "merchant_name"),
	"description":            metadata.TextField("Description", "description"),
	"original_amount":        metadata.NumericField("OriginalAmount", "original_amount", false),
	"original_currency_code": metadata.StringField("OriginalCurrencyCode", "original_currency_code", ""),
	"report_amount":          metadata.NumericField("ReportAmount", "report_amount", false),
	"exchange_rate_ref":      metadata.NullableStringField("ExchangeRateRef", "exchange_rate_ref"),
	"line_digest":            metadata.StringField("LineDigest", "line_digest", ""),
	"status":                 metadata.EnumField("Status", "status", []string{"draft", "submitted", "approved", "rejected", "cancelled"}),
	"row_version":            metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":         metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":         metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
