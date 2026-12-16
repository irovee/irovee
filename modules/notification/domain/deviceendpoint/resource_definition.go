package deviceendpoint

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "device_endpoints"

var ResourceDefinition = metadata.BaseResource("DeviceEndpoint", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"user_id":                metadata.NullableStringField("UserID", "user_id"),
	"audience_id":            metadata.NullableStringField("AudienceID", "audience_id"),
	"platform":               metadata.EnumField("Platform", "platform", []string{"ios", "android", "web"}),
	"device_id":              metadata.NullableStringField("DeviceID", "device_id"),
	"token":                  metadata.TextField("Token", "token"),
	"endpoint":               metadata.TextField("Endpoint", "endpoint"),
	"p256dh":                 metadata.TextField("P256dh", "p256dh"),
	"auth":                   metadata.TextField("Auth", "auth"),
	"locale":                 metadata.NullableStringField("Locale", "locale"),
	"timezone":               metadata.NullableStringField("Timezone", "timezone"),
	"enabled":                metadata.BoolField("Enabled", "enabled", "false"),
	"created_by":             metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":             metadata.NullableStringField("UpdatedBy", "updated_by"),
	"last_seen_at":           metadata.NullableTimeField("LastSeenAt", "last_seen_at"),
	"app_id":                 metadata.StringField("AppID", "app_id", ""),
	"contact_id":             metadata.NullableStringField("ContactID", "contact_id"),
	"disabled_at":            metadata.NullableTimeField("DisabledAt", "disabled_at"),
	"expires_at":             metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"metadata":               metadata.JSONField("Metadata", "metadata"),
	"status":                 metadata.EnumField("Status", "status", []string{"active", "disabled", "invalid", "expired"}),
	"token_hash":             metadata.NullableStringField("TokenHash", "token_hash"),
	"token_hash_algorithm":   metadata.StringField("TokenHashAlgorithm", "token_hash_algorithm", ""),
	"token_hash_key_version": metadata.NullableStringField("TokenHashKeyVersion", "token_hash_key_version"),
	"user_ref":               metadata.NullableStringField("UserRef", "user_ref"),
})
