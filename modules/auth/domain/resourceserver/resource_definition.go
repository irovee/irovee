package resourceserver

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "resource_servers"

var ResourceDefinition = metadata.BaseResource("ResourceServer", TableName, map[string]metadata.FieldDefinition{
	"application_id":                     metadata.UUIDField("ApplicationID", "application_id", false),
	"name":                               metadata.StringField("Name", "name", ""),
	"identifier":                         metadata.StringField("Identifier", "identifier", ""),
	"signing_algorithm":                  metadata.StringField("SigningAlgorithm", "signing_algorithm", ""),
	"signing_key_id":                     metadata.UUIDField("SigningKeyID", "signing_key_id", true),
	"token_lifetime_seconds":             metadata.IntField("TokenLifetimeSeconds", "token_lifetime_seconds", "3600"),
	"token_lifetime_for_browser_seconds": metadata.IntField("TokenLifetimeForBrowserSeconds", "token_lifetime_for_browser_seconds", "900"),
	"allow_offline_access":               metadata.BoolField("AllowOfflineAccess", "allow_offline_access", "false"),
	"enforce_rbac":                       metadata.BoolField("EnforceRbac", "enforce_rbac", "true"),
	"include_permissions_in_token":       metadata.BoolField("IncludePermissionsInToken", "include_permissions_in_token", "false"),
	"skip_consent_for_verifiable_first_party_clients": metadata.BoolField("SkipConsentForVerifiableFirstPartyClients", "skip_consent_for_verifiable_first_party_clients", "false"),
	"status":     metadata.StringField("Status", "status", ""),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":    metadata.BigIntField("Version", "version", false),
})
