package sagahistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "saga_history"

var ResourceDefinition = metadata.BaseResource("SagaHistory", TableName, map[string]metadata.FieldDefinition{
	"sequence_id": metadata.BigIntField("SequenceID", "sequence_id", false),
	"tenant_id":   metadata.LegacyTenantField(false),
	"run_id":      metadata.UUIDField("RunID", "run_id", false),
	"step_key":    metadata.StringField("StepKey", "step_key", ""),
	"event_type":  metadata.StringField("EventType", "event_type", ""),
	"data":        metadata.JSONField("Data", "data"),
	"occurred_at": metadata.TimeField("OccurredAt", "occurred_at"),
})
