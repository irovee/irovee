package clientweborigin

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_web_origins"

var ResourceDefinition = metadata.BaseResource("ClientWebOrigin", TableName, map[string]metadata.FieldDefinition{
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"origin":         metadata.TextField("Origin", "origin"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
})
