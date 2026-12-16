package tenantproviderenablement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_provider_enablements"

var ResourceDefinition = metadata.BaseResource("TenantProviderEnablement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"block_pack_key": metadata.StringField("BlockPackKey", "block_pack_key", ""),
	"disabled_at":    metadata.NullableTimeField("DisabledAt", "disabled_at"),
	"enabled_at":     metadata.NullableTimeField("EnabledAt", "enabled_at"),
	"enabled_by":     metadata.NullableStringField("EnabledBy", "enabled_by"),
	"license_id":     metadata.NullableStringField("LicenseID", "license_id"),
	"provider_key":   metadata.StringField("ProviderKey", "provider_key", ""),
	"site_id":        metadata.StringField("SiteID", "site_id", ""),
	"status":         metadata.EnumField("Status", "status", []string{"enabled", "disabled", "suspended", "revoked"}),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
})
