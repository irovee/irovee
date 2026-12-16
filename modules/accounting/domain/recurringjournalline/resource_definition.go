package recurringjournalline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "recurring_journal_lines"

var ResourceDefinition = metadata.BaseResource("RecurringJournalLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"recurring_journal_id": metadata.UUIDField("RecurringJournalID", "recurring_journal_id", false),
	"line_number":          metadata.IntField("LineNumber", "line_number", ""),
	"account_id":           metadata.UUIDField("AccountID", "account_id", false),
	"debit":                metadata.NumericField("Debit", "debit", false),
	"credit":               metadata.NumericField("Credit", "credit", false),
	"currency":             metadata.StringField("Currency", "currency", ""),
	"dimension_values":     metadata.JSONField("DimensionValues", "dimension_values"),
})
