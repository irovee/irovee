package retentionrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_runs"

var ResourceDefinition = metadata.BaseResource("RetentionRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"run_key":           metadata.TextField("RunKey", "run_key"),
	"policy_version_id": metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"cutoff_at":         metadata.TimeField("CutoffAt", "cutoff_at"),
	"status":            metadata.EnumField("Status", "status", []string{"running", "completed", "failed"}),
	"scanned_count":     metadata.BigIntField("ScannedCount", "scanned_count", false),
	"held_count":        metadata.BigIntField("HeldCount", "held_count", false),
	"disposed_count":    metadata.BigIntField("DisposedCount", "disposed_count", false),
	"failure_code":      metadata.TextField("FailureCode", "failure_code"),
	"started_at":        metadata.TimeField("StartedAt", "started_at"),
	"completed_at":      metadata.NullableTimeField("CompletedAt", "completed_at"),
})
