package consentgrant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "consent_grants"

var ResourceDefinition = metadata.BaseResource("ConsentGrant", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":      metadata.LegacyTenantField(false),
	"user_id":        metadata.UUIDField("UserID", "user_id", false),
	"client_id":      metadata.UUIDField("ClientID", "client_id", false),
	"audience":       metadata.TextField("Audience", "audience"),
	"scope_hash":     metadata.StringField("ScopeHash", "scope_hash", ""),
	"scopes_json":    metadata.JSONField("ScopesJson", "scopes_json"),
	"status":         metadata.StringField("Status", "status", ""),
	"granted_at":     metadata.TimeField("GrantedAt", "granted_at"),
	"revoked_at":     metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"revoked_reason": metadata.TextField("RevokedReason", "revoked_reason"),
})
