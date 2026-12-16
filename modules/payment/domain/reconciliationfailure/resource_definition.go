package reconciliationfailure

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_failures"

var ResourceDefinition = metadata.BaseResource("ReconciliationFailure", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"operation_type": metadata.StringField("OperationType", "operation_type", ""),
	"operation_id":   metadata.UUIDField("OperationID", "operation_id", false),
	"failed_step":    metadata.StringField("FailedStep", "failed_step", ""),
	"reason_code":    metadata.StringField("ReasonCode", "reason_code", ""),
	"attempt_count":  metadata.IntField("AttemptCount", "attempt_count", ""),
})
