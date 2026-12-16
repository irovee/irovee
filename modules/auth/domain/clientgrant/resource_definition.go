package clientgrant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_grants"

var ResourceDefinition = metadata.BaseResource("ClientGrant", TableName, map[string]metadata.FieldDefinition{
	"application_id":     metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":          metadata.UUIDField("ClientID", "client_id", false),
	"resource_server_id": metadata.UUIDField("ResourceServerID", "resource_server_id", false),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
	"revoked_at":         metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"revoked_by":         metadata.NullableStringField("RevokedBy", "revoked_by"),
})
