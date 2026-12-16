package pushcredential

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "push_credentials"

var ResourceDefinition = metadata.BaseResource("PushCredential", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"provider_id":       metadata.NullableStringField("ProviderID", "provider_id"),
	"platform":          metadata.StringField("Platform", "platform", ""),
	"key_id":            metadata.NullableStringField("KeyID", "key_id"),
	"team_id":           metadata.NullableStringField("TeamID", "team_id"),
	"bundle_id":         metadata.NullableStringField("BundleID", "bundle_id"),
	"credentials":       metadata.JSONField("Credentials", "credentials"),
	"vapid_public_key":  metadata.TextField("VapidPublicKey", "vapid_public_key"),
	"vapid_private_key": metadata.TextField("VapidPrivateKey", "vapid_private_key"),
	"enabled":           metadata.BoolField("Enabled", "enabled", "false"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
})
