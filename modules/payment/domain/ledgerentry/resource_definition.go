package ledgerentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "ledger_entries"

var ResourceDefinition = metadata.BaseResource("LedgerEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"source_type":  metadata.StringField("SourceType", "source_type", ""),
	"source_id":    metadata.StringField("SourceID", "source_id", ""),
	"entry_type":   metadata.StringField("EntryType", "entry_type", ""),
	"amount_minor": metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency":     metadata.StringField("Currency", "currency", ""),
	"occurred_at":  metadata.TimeField("OccurredAt", "occurred_at"),
})
