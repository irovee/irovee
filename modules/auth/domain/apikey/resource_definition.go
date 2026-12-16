package apikey

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "api_keys"

var ResourceDefinition = metadata.BaseResource("ApiKey", TableName, map[string]metadata.FieldDefinition{
	"created_by":               metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":               metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":                metadata.LegacyTenantField(false),
	"owner_type":               metadata.StringField("OwnerType", "owner_type", ""),
	"owner_id":                 metadata.StringField("OwnerID", "owner_id", ""),
	"key_prefix":               metadata.StringField("KeyPrefix", "key_prefix", ""),
	"key_hash":                 metadata.StringField("KeyHash", "key_hash", ""),
	"name":                     metadata.StringField("Name", "name", ""),
	"status":                   metadata.StringField("Status", "status", ""),
	"scope":                    metadata.TextField("Scope", "scope"),
	"allowed_scopes":           metadata.TextField("AllowedScopes", "allowed_scopes"),
	"allowed_permissions_json": metadata.TextField("AllowedPermissionsJson", "allowed_permissions_json"),
	"allowed_audiences_json":   metadata.TextField("AllowedAudiencesJson", "allowed_audiences_json"),
	"expires_at":               metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"revoked_at":               metadata.NullableTimeField("RevokedAt", "revoked_at"),
	"revoked_by":               metadata.NullableStringField("RevokedBy", "revoked_by"),
	"revoked_reason":           metadata.TextField("RevokedReason", "revoked_reason"),
	"last_used_at":             metadata.NullableTimeField("LastUsedAt", "last_used_at"),
	"last_used_ip_hash":        metadata.NullableStringField("LastUsedIpHash", "last_used_ip_hash"),
})
