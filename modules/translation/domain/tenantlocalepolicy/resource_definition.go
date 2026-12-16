package tenantlocalepolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_locale_policies"

var ResourceDefinition = metadata.BaseResource("TenantLocalePolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"key":                metadata.StringField("Key", "key", ""),
	"current_version_id": metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
