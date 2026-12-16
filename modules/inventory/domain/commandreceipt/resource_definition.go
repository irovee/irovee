package commandreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "command_receipts"

var ResourceDefinition = metadata.BaseResource("CommandReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"command_type": metadata.StringField("CommandType", "command_type", ""),
	"command_key":  metadata.StringField("CommandKey", "command_key", ""),
	"payload_hash": metadata.StringField("PayloadHash", "payload_hash", ""),
	"resource_id":  metadata.NullableStringField("ResourceID", "resource_id"),
	"response":     metadata.JSONField("Response", "response"),
})
