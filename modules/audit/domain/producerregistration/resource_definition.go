package producerregistration

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "producer_registrations"

var ResourceDefinition = metadata.BaseResource("ProducerRegistration", TableName, map[string]metadata.FieldDefinition{
	"source_module":     metadata.TextField("SourceModule", "source_module"),
	"event_type":        metadata.TextField("EventType", "event_type"),
	"event_version_min": metadata.IntField("EventVersionMin", "event_version_min", ""),
	"event_version_max": metadata.IntField("EventVersionMax", "event_version_max", ""),
	"status":            metadata.EnumField("Status", "status", []string{"active", "disabled"}),
	"notes":             metadata.TextField("Notes", "notes"),
})
