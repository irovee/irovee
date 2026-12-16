package entry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "entries"

var ResourceDefinition = metadata.BaseResource("Entry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"account_id":         metadata.UUIDField("AccountID", "account_id", false),
	"amount_minor":       metadata.BigIntField("AmountMinor", "amount_minor", false),
	"direction":          metadata.EnumField("Direction", "direction", []string{"debit", "credit"}),
	"entry_role":         metadata.EnumField("EntryRole", "entry_role", []string{"program_funding", "wallet_liability", "merchant_settlement", "program_breakage"}),
	"ledger_account_ref": metadata.StringField("LedgerAccountRef", "ledger_account_ref", ""),
	"occurred_at":        metadata.TimeField("OccurredAt", "occurred_at"),
	"reversal_of_id":     metadata.UUIDField("ReversalOfID", "reversal_of_id", true),
	"transaction_id":     metadata.UUIDField("TransactionID", "transaction_id", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
