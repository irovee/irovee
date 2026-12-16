package clientscope

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_scopes"

var ResourceDefinition = metadata.BaseResource("ClientScope", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"scope_id":       metadata.UUIDField("ScopeID", "scope_id", false),
})
