package journalline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "journal_lines"

var ResourceDefinition = metadata.BaseResource("JournalLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"account_id":       metadata.TextField("AccountID", "account_id"),
	"base_credit":      metadata.NumericField("BaseCredit", "base_credit", false),
	"base_debit":       metadata.NumericField("BaseDebit", "base_debit", false),
	"credit":           metadata.NumericField("Credit", "credit", false),
	"currency":         metadata.StringField("Currency", "currency", ""),
	"debit":            metadata.NumericField("Debit", "debit", false),
	"description":      metadata.TextField("Description", "description"),
	"dimensions":       metadata.JSONField("Dimensions", "dimensions"),
	"exchange_rate":    metadata.NumericField("ExchangeRate", "exchange_rate", false),
	"journal_entry_id": metadata.TextField("JournalEntryID", "journal_entry_id"),
	"line_number":      metadata.IntField("LineNumber", "line_number", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
