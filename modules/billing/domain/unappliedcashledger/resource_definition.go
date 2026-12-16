package unappliedcashledger

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "unapplied_cash_ledger"

var ResourceDefinition = metadata.BaseResource("UnappliedCashLedger", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"unapplied_cash_balance_id": metadata.UUIDField("UnappliedCashBalanceID", "unapplied_cash_balance_id", false),
	"entry_type":                metadata.StringField("EntryType", "entry_type", ""),
	"source_type":               metadata.StringField("SourceType", "source_type", ""),
	"source_id":                 metadata.UUIDField("SourceID", "source_id", false),
	"payment_receipt_id":        metadata.UUIDField("PaymentReceiptID", "payment_receipt_id", false),
	"amount_minor":              metadata.BigIntField("AmountMinor", "amount_minor", false),
	"reversal_of_entry_id":      metadata.UUIDField("ReversalOfEntryID", "reversal_of_entry_id", true),
	"effective_at":              metadata.TimeField("EffectiveAt", "effective_at"),
})
