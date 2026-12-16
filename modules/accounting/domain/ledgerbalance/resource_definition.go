package ledgerbalance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "ledger_balances"

var ResourceDefinition = metadata.BaseResource("LedgerBalance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"account_id":         metadata.TextField("AccountID", "account_id"),
	"accounting_book_id": metadata.TextField("AccountingBookID", "accounting_book_id"),
	"credit":             metadata.NumericField("Credit", "credit", false),
	"currency":           metadata.StringField("Currency", "currency", ""),
	"debit":              metadata.NumericField("Debit", "debit", false),
	"fiscal_period_id":   metadata.TextField("FiscalPeriodID", "fiscal_period_id"),
	"net":                metadata.NumericField("Net", "net", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
