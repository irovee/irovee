package storagereconciliationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storage_reconciliation_runs"

var ResourceDefinition = metadata.BaseResource("StorageReconciliationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"run_key":       metadata.StringField("RunKey", "run_key", ""),
	"provider_key":  metadata.StringField("ProviderKey", "provider_key", ""),
	"scope_json":    metadata.JSONField("ScopeJson", "scope_json"),
	"base_job_ref":  metadata.StringField("BaseJobRef", "base_job_ref", ""),
	"cursor_json":   metadata.JSONField("CursorJson", "cursor_json"),
	"checked_count": metadata.BigIntField("CheckedCount", "checked_count", false),
	"finding_count": metadata.BigIntField("FindingCount", "finding_count", false),
	"completed_at":  metadata.NullableTimeField("CompletedAt", "completed_at"),
	"status":        metadata.StringField("Status", "status", ""),
	"row_version":   metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
})
