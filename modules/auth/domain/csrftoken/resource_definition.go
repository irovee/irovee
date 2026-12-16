package csrftoken

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "csrf_tokens"

var ResourceDefinition = metadata.BaseResource("CsrfToken", TableName, map[string]metadata.FieldDefinition{
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":    metadata.LegacyTenantField(false),
	"context_hash": metadata.StringField("ContextHash", "context_hash", ""),
	"token_hash":   metadata.StringField("TokenHash", "token_hash", ""),
	"status":       metadata.StringField("Status", "status", ""),
	"expires_at":   metadata.TimeField("ExpiresAt", "expires_at"),
	"used_at":      metadata.NullableTimeField("UsedAt", "used_at"),
})
