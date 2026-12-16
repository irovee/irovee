package reconciliationitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_items"

var ResourceDefinition = metadata.BaseResource("ReconciliationItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"reconciliation_run_id": metadata.UUIDField("ReconciliationRunID", "reconciliation_run_id", false),
	"source_ref":            metadata.StringField("SourceRef", "source_ref", ""),
	"journal_id":            metadata.UUIDField("JournalID", "journal_id", true),
	"account_id":            metadata.UUIDField("AccountID", "account_id", true),
	"source_amount":         metadata.NumericField("SourceAmount", "source_amount", false),
	"ledger_amount":         metadata.NumericField("LedgerAmount", "ledger_amount", false),
	"difference_amount":     metadata.NumericField("DifferenceAmount", "difference_amount", false),
	"status":                metadata.EnumField("Status", "status", []string{"matched", "unmatched", "explained", "adjusted"}),
	"explanation":           metadata.TextField("Explanation", "explanation"),
	"adjustment_journal_id": metadata.UUIDField("AdjustmentJournalID", "adjustment_journal_id", true),
	"resolved_by":           metadata.NullableStringField("ResolvedBy", "resolved_by"),
	"resolved_at":           metadata.NullableTimeField("ResolvedAt", "resolved_at"),
})
