package sourcecheckpoint

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "source_checkpoints"

var ResourceDefinition = metadata.BaseResource("SourceCheckpoint", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"source_module":    metadata.TextField("SourceModule", "source_module"),
	"event_type":       metadata.TextField("EventType", "event_type"),
	"last_event_id":    metadata.TextField("LastEventID", "last_event_id"),
	"accepted_count":   metadata.BigIntField("AcceptedCount", "accepted_count", false),
	"last_occurred_at": metadata.TimeField("LastOccurredAt", "last_occurred_at"),
	"last_received_at": metadata.TimeField("LastReceivedAt", "last_received_at"),
})
