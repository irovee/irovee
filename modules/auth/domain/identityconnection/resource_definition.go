package identityconnection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "identity_connections"

var ResourceDefinition = metadata.BaseResource("IdentityConnection", TableName, map[string]metadata.FieldDefinition{
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"config_version": metadata.IntField("ConfigVersion", "config_version", "1"),
	"connection_key": metadata.StringField("ConnectionKey", "connection_key", ""),
	"issuer":         metadata.StringField("Issuer", "issuer", ""),
	"protocol":       metadata.EnumField("Protocol", "protocol", []string{"oidc", "saml", "scim", "ldap"}),
	"realm_id":       metadata.UUIDField("RealmID", "realm_id", false),
	"secret_ref":     metadata.NullableStringField("SecretRef", "secret_ref"),
	"status":         metadata.EnumField("Status", "status", []string{"draft", "active", "suspended", "retired"}),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
