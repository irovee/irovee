package authenticator

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "authenticators"

var ResourceDefinition = metadata.BaseResource("Authenticator", TableName, map[string]metadata.FieldDefinition{
	"account_id":            metadata.UUIDField("AccountID", "account_id", false),
	"authenticator_type":    metadata.EnumField("AuthenticatorType", "authenticator_type", []string{"password", "passkey", "totp", "recovery", "device_key", "federated"}),
	"credential_id_hash":    metadata.NullableStringField("CredentialIDHash", "credential_id_hash"),
	"encrypted_material":    metadata.TextField("EncryptedMaterial", "encrypted_material"),
	"expires_at":            metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"key_reference":         metadata.NullableStringField("KeyReference", "key_reference"),
	"last_used_at":          metadata.NullableTimeField("LastUsedAt", "last_used_at"),
	"profile_version":       metadata.StringField("ProfileVersion", "profile_version", ""),
	"realm_id":              metadata.UUIDField("RealmID", "realm_id", false),
	"secret_hash":           metadata.TextField("SecretHash", "secret_hash"),
	"status":                metadata.EnumField("Status", "status", []string{"pending", "active", "suspended", "revoked", "retired"}),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"force_change_required": metadata.BoolField("ForceChangeRequired", "force_change_required", "false"),
})
