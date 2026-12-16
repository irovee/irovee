package reconciliationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_runs"

var ResourceDefinition = metadata.BaseResource("ReconciliationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"accounting_book_id":  metadata.UUIDField("AccountingBookID", "accounting_book_id", false),
	"fiscal_period_id":    metadata.UUIDField("FiscalPeriodID", "fiscal_period_id", false),
	"reconciliation_type": metadata.EnumField("ReconciliationType", "reconciliation_type", []string{"source", "bank", "clearing", "control_account", "balance_rebuild"}),
	"source_module":       metadata.StringField("SourceModule", "source_module", ""),
	"source_snapshot_ref": metadata.StringField("SourceSnapshotRef", "source_snapshot_ref", ""),
	"source_digest":       metadata.StringField("SourceDigest", "source_digest", ""),
	"ledger_digest":       metadata.StringField("LedgerDigest", "ledger_digest", ""),
	"status":              metadata.EnumField("Status", "status", []string{"running", "matched", "differences_found", "certified", "failed"}),
	"difference_count":    metadata.BigIntField("DifferenceCount", "difference_count", false),
	"started_at":          metadata.TimeField("StartedAt", "started_at"),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
})
