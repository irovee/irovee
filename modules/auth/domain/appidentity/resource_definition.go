package appidentity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_identities"

var ResourceDefinition = metadata.BaseResource("AppIdentity", TableName, map[string]metadata.FieldDefinition{
	"application_id":         metadata.UUIDField("ApplicationID", "application_id", false),
	"site_id":                metadata.StringField("SiteID", "site_id", ""),
	"handle":                 metadata.StringField("Handle", "handle", ""),
	"display_name":           metadata.StringField("DisplayName", "display_name", ""),
	"audience":               metadata.StringField("Audience", "audience", ""),
	"resource_server_id":     metadata.UUIDField("ResourceServerID", "resource_server_id", false),
	"api_client_id":          metadata.UUIDField("ApiClientID", "api_client_id", false),
	"customer_web_client_id": metadata.UUIDField("CustomerWebClientID", "customer_web_client_id", false),
	"admin_web_client_id":    metadata.UUIDField("AdminWebClientID", "admin_web_client_id", false),
	"mobile_client_id":       metadata.UUIDField("MobileClientID", "mobile_client_id", false),
	"identity_policy":        metadata.JSONField("IdentityPolicy", "identity_policy"),
	"configuration_digest":   metadata.StringField("ConfigurationDigest", "configuration_digest", ""),
	"status":                 metadata.StringField("Status", "status", ""),
	"version":                metadata.BigIntField("Version", "version", false),
	"last_error_code":        metadata.NullableStringField("LastErrorCode", "last_error_code"),
})
