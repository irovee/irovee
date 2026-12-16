package queue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "queues"

var ResourceDefinition = metadata.BaseResource("Queue", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	"code":      metadata.StringField("Code", "code", ""),
	"name":      metadata.StringField("Name", "name", ""),
	"channel":   metadata.StringField("Channel", "channel", ""),
	"status":    metadata.StringField("Status", "status", ""),
	"version":   metadata.BigIntField("Version", "version", false),
})
