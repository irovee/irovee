package balancecheckpoint

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "balance_checkpoints"

var ResourceDefinition = metadata.BaseResource("BalanceCheckpoint", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"accounting_book_id": metadata.UUIDField("AccountingBookID", "accounting_book_id", false),
	"fiscal_period_id":   metadata.UUIDField("FiscalPeriodID", "fiscal_period_id", false),
	"posting_sequence":   metadata.BigIntField("PostingSequence", "posting_sequence", false),
	"balance_digest":     metadata.StringField("BalanceDigest", "balance_digest", ""),
	"journal_count":      metadata.BigIntField("JournalCount", "journal_count", false),
	"debit_total":        metadata.NumericField("DebitTotal", "debit_total", false),
	"credit_total":       metadata.NumericField("CreditTotal", "credit_total", false),
	"status":             metadata.EnumField("Status", "status", []string{"verified", "mismatch"}),
	"verified_at":        metadata.TimeField("VerifiedAt", "verified_at"),
})
