package complianceaccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "compliance_accounts"

var ResourceDefinition = metadata.BaseResource("ComplianceAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"code":           metadata.StringField("Code", "code", ""),
	"provider":       metadata.EnumField("Provider", "provider", []string{"cleartax"}),
	"base_url":       metadata.StringField("BaseUrl", "base_url", ""),
	"gstin":          metadata.StringField("Gstin", "gstin", ""),
	"auth_token_ref": metadata.StringField("AuthTokenRef", "auth_token_ref", ""),
	"branch":         metadata.NullableStringField("Branch", "branch"),
	"status":         metadata.EnumField("Status", "status", []string{"active", "disabled"}),
})
