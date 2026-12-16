package clientgranttype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_grant_types"

var ResourceDefinition = metadata.BaseResource("ClientGrantType", TableName, map[string]metadata.FieldDefinition{
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"grant_type":     metadata.StringField("GrantType", "grant_type", ""),
})
