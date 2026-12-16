package jwtsigningkey

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "jwt_signing_keys"

var ResourceDefinition = metadata.BaseResource("JwtSigningKey", TableName, map[string]metadata.FieldDefinition{
	"created_by":            metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":            metadata.NullableStringField("UpdatedBy", "updated_by"),
	"realm_id":              metadata.UUIDField("RealmID", "realm_id", false),
	"algorithm":             metadata.StringField("Algorithm", "algorithm", ""),
	"kid":                   metadata.StringField("Kid", "kid", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"encrypted_private_key": metadata.TextField("EncryptedPrivateKey", "encrypted_private_key"),
	"public_key_pem":        metadata.TextField("PublicKeyPem", "public_key_pem"),
	"fingerprint":           metadata.StringField("Fingerprint", "fingerprint", ""),
	"activated_at":          metadata.NullableTimeField("ActivatedAt", "activated_at"),
	"retiring_at":           metadata.NullableTimeField("RetiringAt", "retiring_at"),
	"retired_at":            metadata.NullableTimeField("RetiredAt", "retired_at"),
	"revoked_at":            metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"revoked_reason":        metadata.TextField("RevokedReason", "revoked_reason"),
})
