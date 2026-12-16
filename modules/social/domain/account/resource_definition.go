package account

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "accounts"

var ResourceDefinition = metadata.BaseResource("Account", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"provider":         metadata.StringField("Provider", "provider", ""),
	"account_ref":      metadata.StringField("AccountRef", "account_ref", ""),
	"display_name":     metadata.NullableStringField("DisplayName", "display_name"),
	"access_token":     metadata.TextField("AccessToken", "access_token"),
	"refresh_token":    metadata.TextField("RefreshToken", "refresh_token"),
	"token_expires_at": metadata.NullableStringField("TokenExpiresAt", "token_expires_at"),
	"scopes":           metadata.TextField("Scopes", "scopes"),
	"status":           metadata.StringField("Status", "status", ""),
	"metadata":         metadata.JSONField("Metadata", "metadata"),
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
})
