package supplierreconciliationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_reconciliation_runs"

var ResourceDefinition = metadata.BaseResource("SupplierReconciliationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"status":              metadata.StringField("Status", "status", ""),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":      metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":      metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"run_key":             metadata.StringField("RunKey", "run_key", ""),
	"reconciliation_type": metadata.StringField("ReconciliationType", "reconciliation_type", ""),
	"source_watermark":    metadata.StringField("SourceWatermark", "source_watermark", ""),
	"cursor_json":         metadata.JSONField("CursorJson", "cursor_json"),
	"checked_count":       metadata.BigIntField("CheckedCount", "checked_count", false),
	"mismatch_count":      metadata.BigIntField("MismatchCount", "mismatch_count", false),
	"repaired_count":      metadata.BigIntField("RepairedCount", "repaired_count", false),
	"result_digest":       metadata.NullableStringField("ResultDigest", "result_digest"),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
	"failure_code":        metadata.NullableStringField("FailureCode", "failure_code"),
})
