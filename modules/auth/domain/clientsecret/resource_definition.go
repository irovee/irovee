package clientsecret

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "client_secrets"

var ResourceDefinition = metadata.BaseResource("ClientSecret", TableName, map[string]metadata.FieldDefinition{
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"secret_prefix":  metadata.StringField("SecretPrefix", "secret_prefix", ""),
	"secret_hash":    metadata.StringField("SecretHash", "secret_hash", ""),
	"status":         metadata.StringField("Status", "status", ""),
	"activated_at":   metadata.TimeField("ActivatedAt", "activated_at"),
	"retiring_at":    metadata.NullableTimeField("RetiringAt", "retiring_at"),
	"revoked_at":     metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"expires_at":     metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"revoked_by":     metadata.NullableStringField("RevokedBy", "revoked_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
})
