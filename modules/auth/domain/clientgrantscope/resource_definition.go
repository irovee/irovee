package clientgrantscope

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_grant_scopes"

var ResourceDefinition = metadata.BaseResource("ClientGrantScope", TableName, map[string]metadata.FieldDefinition{
	"application_id":           metadata.UUIDField("ApplicationID", "application_id", false),
	"client_grant_id":          metadata.UUIDField("ClientGrantID", "client_grant_id", false),
	"resource_server_scope_id": metadata.UUIDField("ResourceServerScopeID", "resource_server_scope_id", false),
	"created_by":               metadata.NullableStringField("CreatedBy", "created_by"),
})
