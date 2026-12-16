package commandreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "command_receipts"

var ResourceDefinition = metadata.BaseResource("CommandReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"command":         metadata.StringField("Command", "command", ""),
	"resource_id":     metadata.UUIDField("ResourceID", "resource_id", false),
	"request_hash":    metadata.StringField("RequestHash", "request_hash", ""),
	"response":        metadata.JSONField("Response", "response"),
})
