package identityrealm

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "identity_realms"

var ResourceDefinition = metadata.BaseResource("IdentityRealm", TableName, map[string]metadata.FieldDefinition{
	"configuration_region":       metadata.StringField("ConfigurationRegion", "configuration_region", ""),
	"issuer":                     metadata.StringField("Issuer", "issuer", ""),
	"jwt_signing_alg":            metadata.EnumField("JwtSigningAlg", "jwt_signing_alg", []string{"RS256", "ES256", "EdDSA"}),
	"name":                       metadata.StringField("Name", "name", ""),
	"passkey_relying_party_id":   metadata.StringField("PasskeyRelyingPartyID", "passkey_relying_party_id", ""),
	"passkey_relying_party_name": metadata.StringField("PasskeyRelyingPartyName", "passkey_relying_party_name", ""),
	"published_policy_digest":    metadata.StringField("PublishedPolicyDigest", "published_policy_digest", ""),
	"published_policy_version":   metadata.StringField("PublishedPolicyVersion", "published_policy_version", ""),
	"slug":                       metadata.StringField("Slug", "slug", ""),
	"status":                     metadata.EnumField("Status", "status", []string{"provisioning", "active", "suspended", "retired"}),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
