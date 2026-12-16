package customerordercommand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_order_commands"

var ResourceDefinition = metadata.BaseResource("CustomerOrderCommand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"order_id":         metadata.UUIDField("OrderID", "order_id", false),
	"command_id":       metadata.UUIDField("CommandID", "command_id", false),
	"command_type":     metadata.StringField("CommandType", "command_type", ""),
	"request_digest":   metadata.StringField("RequestDigest", "request_digest", ""),
	"response_version": metadata.BigIntField("ResponseVersion", "response_version", false),
})
