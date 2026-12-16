package appidentitybinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "app_identity_bindings"

var ResourceDefinition = metadata.BaseResource("AppIdentityBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"site_id":                metadata.StringField("SiteID", "site_id", ""),
	"status":                 metadata.EnumField("Status", "status", []string{"pending", "ready", "failed"}),
	"failure_code":           metadata.StringField("FailureCode", "failure_code", ""),
	"issuer":                 metadata.StringField("Issuer", "issuer", ""),
	"discovery_url":          metadata.StringField("DiscoveryUrl", "discovery_url", ""),
	"audience":               metadata.StringField("Audience", "audience", ""),
	"api_client_id":          metadata.StringField("ApiClientID", "api_client_id", ""),
	"customer_web_client_id": metadata.StringField("CustomerWebClientID", "customer_web_client_id", ""),
	"admin_web_client_id":    metadata.StringField("AdminWebClientID", "admin_web_client_id", ""),
	"mobile_client_id":       metadata.StringField("MobileClientID", "mobile_client_id", ""),
	"configuration_digest":   metadata.StringField("ConfigurationDigest", "configuration_digest", ""),
	"evidence":               metadata.JSONField("Evidence", "evidence"),
})
