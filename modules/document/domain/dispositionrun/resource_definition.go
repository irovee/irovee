package dispositionrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "disposition_runs"

var ResourceDefinition = metadata.BaseResource("DispositionRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"run_key":            metadata.StringField("RunKey", "run_key", ""),
	"audit_decision_ref": metadata.StringField("AuditDecisionRef", "audit_decision_ref", ""),
	"manifest_hash":      metadata.StringField("ManifestHash", "manifest_hash", ""),
	"base_purge_run_ref": metadata.NullableStringField("BasePurgeRunRef", "base_purge_run_ref"),
	"cursor_json":        metadata.JSONField("CursorJson", "cursor_json"),
	"processed_count":    metadata.BigIntField("ProcessedCount", "processed_count", false),
	"retained_count":     metadata.BigIntField("RetainedCount", "retained_count", false),
	"deleted_count":      metadata.BigIntField("DeletedCount", "deleted_count", false),
	"completed_at":       metadata.NullableTimeField("CompletedAt", "completed_at"),
	"status":             metadata.StringField("Status", "status", ""),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
})
