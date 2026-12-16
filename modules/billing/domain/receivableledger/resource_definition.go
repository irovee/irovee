package receivableledger

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "receivable_ledger"

var ResourceDefinition = metadata.BaseResource("ReceivableLedger", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"credit_amount":         metadata.NumericField("CreditAmount", "credit_amount", false),
	"currency_ref":          metadata.StringField("CurrencyRef", "currency_ref", ""),
	"debit_amount":          metadata.NumericField("DebitAmount", "debit_amount", false),
	"entry_key":             metadata.StringField("EntryKey", "entry_key", ""),
	"entry_type":            metadata.EnumField("EntryType", "entry_type", []string{"payment_applied", "unapplied_credit", "refund_reversal"}),
	"receivable_account_id": metadata.UUIDField("ReceivableAccountID", "receivable_account_id", false),
	"reversal_of":           metadata.UUIDField("ReversalOf", "reversal_of", true),
	"source_ref":            metadata.StringField("SourceRef", "source_ref", ""),
	"source_type":           metadata.StringField("SourceType", "source_type", ""),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
