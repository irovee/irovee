package clienttenantbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_tenant_bindings"

var ResourceDefinition = metadata.BaseResource("ClientTenantBinding", TableName, map[string]metadata.FieldDefinition{
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"tenant_id":      metadata.LegacyTenantField(false),
	"status":         metadata.StringField("Status", "status", ""),
	"expires_at":     metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
