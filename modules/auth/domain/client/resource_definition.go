package client

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "clients"

var ResourceDefinition = metadata.BaseResource("Client", TableName, map[string]metadata.FieldDefinition{
	"created_by":                           metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":                           metadata.NullableStringField("UpdatedBy", "updated_by"),
	"application_id":                       metadata.UUIDField("ApplicationID", "application_id", false),
	"name":                                 metadata.StringField("Name", "name", ""),
	"secret_hash":                          metadata.StringField("SecretHash", "secret_hash", ""),
	"redirect_uris":                        metadata.TextField("RedirectUris", "redirect_uris"),
	"grant_types":                          metadata.TextField("GrantTypes", "grant_types"),
	"default_scopes":                       metadata.TextField("DefaultScopes", "default_scopes"),
	"signing_alg":                          metadata.StringField("SigningAlg", "signing_alg", ""),
	"key_id":                               metadata.NullableStringField("KeyID", "key_id"),
	"hmac_secret":                          metadata.TextField("HmacSecret", "hmac_secret"),
	"public_key_pem":                       metadata.TextField("PublicKeyPem", "public_key_pem"),
	"private_key_pem":                      metadata.TextField("PrivateKeyPem", "private_key_pem"),
	"confidential":                         metadata.BoolField("Confidential", "confidential", "true"),
	"disabled":                             metadata.BoolField("Disabled", "disabled", "false"),
	"require_pkce":                         metadata.BoolField("RequirePkce", "require_pkce", "true"),
	"allow_refresh":                        metadata.BoolField("AllowRefresh", "allow_refresh", "true"),
	"mobile_login_mode":                    metadata.StringField("MobileLoginMode", "mobile_login_mode", ""),
	"secret_rotated_at":                    metadata.NullableTimeField("SecretRotatedAt", "secret_rotated_at"),
	"client_type":                          metadata.StringField("ClientType", "client_type", ""),
	"application_type":                     metadata.StringField("ApplicationType", "application_type", ""),
	"token_endpoint_auth_method":           metadata.StringField("TokenEndpointAuthMethod", "token_endpoint_auth_method", ""),
	"id_token_signing_alg":                 metadata.StringField("IDTokenSigningAlg", "id_token_signing_alg", ""),
	"access_token_signing_alg":             metadata.StringField("AccessTokenSigningAlg", "access_token_signing_alg", ""),
	"require_par":                          metadata.BoolField("RequirePar", "require_par", "false"),
	"require_dpop":                         metadata.BoolField("RequireDpop", "require_dpop", "false"),
	"refresh_token_rotation_type":          metadata.StringField("RefreshTokenRotationType", "refresh_token_rotation_type", ""),
	"refresh_token_reuse_interval_seconds": metadata.IntField("RefreshTokenReuseIntervalSeconds", "refresh_token_reuse_interval_seconds", "0"),
	"access_token_lifetime_seconds":        metadata.IntField("AccessTokenLifetimeSeconds", "access_token_lifetime_seconds", "3600"),
	"id_token_lifetime_seconds":            metadata.IntField("IDTokenLifetimeSeconds", "id_token_lifetime_seconds", "3600"),
	"authorization_code_lifetime_seconds":  metadata.IntField("AuthorizationCodeLifetimeSeconds", "authorization_code_lifetime_seconds", "300"),
	"session_lifetime_seconds":             metadata.IntField("SessionLifetimeSeconds", "session_lifetime_seconds", "86400"),
	"idle_session_lifetime_seconds":        metadata.IntField("IdleSessionLifetimeSeconds", "idle_session_lifetime_seconds", "3600"),
	"organization_usage":                   metadata.StringField("OrganizationUsage", "organization_usage", ""),
	"organization_require_behavior":        metadata.StringField("OrganizationRequireBehavior", "organization_require_behavior", ""),
	"first_party":                          metadata.BoolField("FirstParty", "first_party", "false"),
	"status":                               metadata.StringField("Status", "status", ""),
})
