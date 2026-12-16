package history

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "history"

var ResourceDefinition = metadata.BaseResource("History", TableName, map[string]metadata.FieldDefinition{
	"sequence_id":   metadata.BigIntField("SequenceID", "sequence_id", true),
	"event_id":      metadata.StringField("EventID", "event_id", ""),
	"tenant_id":     metadata.LegacyTenantField(false),
	"instance_id":   metadata.NullableStringField("InstanceID", "instance_id"),
	"task_id":       metadata.NullableStringField("TaskID", "task_id"),
	"event_type":    metadata.StringField("EventType", "event_type", ""),
	"actor_user_id": metadata.NullableStringField("ActorUserID", "actor_user_id"),
	"data":          metadata.JSONField("Data", "data"),
	"occurred_at":   metadata.TimeField("OccurredAt", "occurred_at"),
})
