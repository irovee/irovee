package modulepurgeeventinbox

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "module_purge_event_inbox"

var ResourceDefinition = metadata.BaseResource("ModulePurgeEventInbox", TableName, map[string]metadata.FieldDefinition{
	"event_id":    metadata.TextField("EventID", "event_id"),
	"job_id":      metadata.UUIDField("JobID", "job_id", false),
	"event_type":  metadata.TextField("EventType", "event_type"),
	"received_at": metadata.TimeField("ReceivedAt", "received_at"),
})
