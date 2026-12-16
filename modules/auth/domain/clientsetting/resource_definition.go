package clientsetting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_settings"

var ResourceDefinition = metadata.BaseResource("ClientSetting", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"settings":       metadata.JSONField("Settings", "settings"),
})
