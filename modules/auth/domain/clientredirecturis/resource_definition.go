package clientredirecturis

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_redirect_uris"

var ResourceDefinition = metadata.BaseResource("ClientRedirectUris", TableName, map[string]metadata.FieldDefinition{
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"redirect_uri":   metadata.TextField("RedirectUri", "redirect_uri"),
	"uri_type":       metadata.StringField("UriType", "uri_type", ""),
	"status":         metadata.StringField("Status", "status", ""),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
})
