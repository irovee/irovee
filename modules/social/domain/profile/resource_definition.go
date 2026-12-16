package profile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "profiles"

var ResourceDefinition = metadata.BaseResource("Profile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"account_id":   metadata.StringField("AccountID", "account_id", ""),
	"provider":     metadata.StringField("Provider", "provider", ""),
	"profile_ref":  metadata.StringField("ProfileRef", "profile_ref", ""),
	"username":     metadata.NullableStringField("Username", "username"),
	"display_name": metadata.NullableStringField("DisplayName", "display_name"),
	"profile_url":  metadata.NullableStringField("ProfileUrl", "profile_url"),
	"avatar_url":   metadata.NullableStringField("AvatarUrl", "avatar_url"),
	"status":       metadata.StringField("Status", "status", ""),
	"metadata":     metadata.JSONField("Metadata", "metadata"),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
	"timezone":     metadata.StringField("Timezone", "timezone", ""),
})
