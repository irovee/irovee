package reconciliationcase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_cases"

var ResourceDefinition = metadata.BaseResource("ReconciliationCase", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"operation_type":  metadata.StringField("OperationType", "operation_type", ""),
	"source_event_id": metadata.UUIDField("SourceEventID", "source_event_id", false),
	"source_id":       metadata.StringField("SourceID", "source_id", ""),
	"failed_step":     metadata.StringField("FailedStep", "failed_step", ""),
	"reason_code":     metadata.StringField("ReasonCode", "reason_code", ""),
	"attempt_count":   metadata.IntField("AttemptCount", "attempt_count", ""),
	"status":          metadata.EnumField("Status", "status", []string{"open", "resolved"}),
	"resolved_at":     metadata.NullableTimeField("ResolvedAt", "resolved_at"),
})
