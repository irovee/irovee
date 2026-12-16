package resourceserverscope

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "resource_server_scopes"

var ResourceDefinition = metadata.BaseResource("ResourceServerScope", TableName, map[string]metadata.FieldDefinition{
	"application_id":     metadata.UUIDField("ApplicationID", "application_id", false),
	"resource_server_id": metadata.UUIDField("ResourceServerID", "resource_server_id", false),
	"scope_key":          metadata.StringField("ScopeKey", "scope_key", ""),
	"display_name":       metadata.NullableStringField("DisplayName", "display_name"),
	"description":        metadata.TextField("Description", "description"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
