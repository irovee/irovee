package provideraccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "provider_accounts"

var ResourceDefinition = metadata.BaseResource("ProviderAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"code":           metadata.StringField("Code", "code", ""),
	"provider":       metadata.EnumField("Provider", "provider", []string{"shiprocket", "delhivery", "deterministic"}),
	"base_url":       metadata.StringField("BaseUrl", "base_url", ""),
	"auth_token_ref": metadata.StringField("AuthTokenRef", "auth_token_ref", ""),
	"status":         metadata.EnumField("Status", "status", []string{"active", "inactive"}),
})
