package connectionclient

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "connection_clients"

var ResourceDefinition = metadata.BaseResource("ConnectionClient", TableName, map[string]metadata.FieldDefinition{
	"connection_id": metadata.UUIDField("ConnectionID", "connection_id", false),
	"client_id":     metadata.UUIDField("ClientID", "client_id", false),
	"tenant_id":     metadata.LegacyTenantField(false),
	"is_enabled":    metadata.BoolField("IsEnabled", "is_enabled", "true"),
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
})
