package reconciliationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_runs"

var ResourceDefinition = metadata.BaseResource("ReconciliationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"scope":         metadata.StringField("Scope", "scope", ""),
	"status":        metadata.EnumField("Status", "status", []string{"running", "completed", "failed"}),
	"started_at":    metadata.TimeField("StartedAt", "started_at"),
	"completed_at":  metadata.NullableTimeField("CompletedAt", "completed_at"),
	"result_digest": metadata.NullableStringField("ResultDigest", "result_digest"),
	"finding_count": metadata.BigIntField("FindingCount", "finding_count", false),
})
