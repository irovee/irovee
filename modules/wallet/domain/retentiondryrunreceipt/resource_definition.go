package retentiondryrunreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_dry_run_receipts"

var ResourceDefinition = metadata.BaseResource("RetentionDryRunReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"plan_id":                metadata.TextField("PlanID", "plan_id"),
	"module_name":            metadata.TextField("ModuleName", "module_name"),
	"manifest_digest":        metadata.StringField("ManifestDigest", "manifest_digest", ""),
	"command_digest":         metadata.StringField("CommandDigest", "command_digest", ""),
	"cutoff":                 metadata.TimeField("Cutoff", "cutoff"),
	"legal_hold_mode":        metadata.EnumField("LegalHoldMode", "legal_hold_mode", []string{"NONE", "RETAIN_WHOLE_BATCH"}),
	"legal_hold_evidence_id": metadata.TextField("LegalHoldEvidenceID", "legal_hold_evidence_id"),
	"selector_counts_json":   metadata.JSONField("SelectorCountsJson", "selector_counts_json"),
	"total_matching_rows":    metadata.BigIntField("TotalMatchingRows", "total_matching_rows", false),
	"status":                 metadata.EnumField("Status", "status", []string{"DRY_RUN_ONLY_DESTRUCTIVE_EXECUTION_DISABLED"}),
	"execution_enabled":      metadata.BoolField("ExecutionEnabled", "execution_enabled", "false"),
	"receipt_digest":         metadata.StringField("ReceiptDigest", "receipt_digest", ""),
	"planned_at":             metadata.TimeField("PlannedAt", "planned_at"),
})
