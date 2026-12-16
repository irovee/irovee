package reconciliationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_runs"

var ResourceDefinition = metadata.BaseResource("ReconciliationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"run_type":      metadata.StringField("RunType", "run_type", ""),
	"status":        metadata.StringField("Status", "status", ""),
	"started_at":    metadata.TimeField("StartedAt", "started_at"),
	"completed_at":  metadata.NullableTimeField("CompletedAt", "completed_at"),
	"result_digest": metadata.NullableStringField("ResultDigest", "result_digest"),
	"version":       metadata.BigIntField("Version", "version", false),
})
