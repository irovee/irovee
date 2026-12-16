package clientlogouturis

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_logout_uris"

var ResourceDefinition = metadata.BaseResource("ClientLogoutUris", TableName, map[string]metadata.FieldDefinition{
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"logout_uri":     metadata.TextField("LogoutUri", "logout_uri"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
})
