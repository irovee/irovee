package tenantmoduleentitlement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_module_entitlements"

var ResourceDefinition = metadata.BaseResource("TenantModuleEntitlement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"app_id":               metadata.UUIDField("AppID", "app_id", false),
	"module_key":           metadata.TextField("ModuleKey", "module_key"),
	"status":               metadata.EnumField("Status", "status", []string{"pending_purge"}),
	"enabled_at":           metadata.NullableTimeField("EnabledAt", "enabled_at"),
	"removal_requested_at": metadata.NullableTimeField("RemovalRequestedAt", "removal_requested_at"),
	"purge_after":          metadata.NullableTimeField("PurgeAfter", "purge_after"),
	"purged_at":            metadata.NullableTimeField("PurgedAt", "purged_at"),
	"updated_by":           metadata.TextField("UpdatedBy", "updated_by"),
})
