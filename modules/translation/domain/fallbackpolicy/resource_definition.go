package fallbackpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fallback_policies"

var ResourceDefinition = metadata.BaseResource("FallbackPolicy", TableName, map[string]metadata.FieldDefinition{
	// legacy: carried-over owner_tenant_id (descriptor/reference, not a scope discriminator).
	"owner_tenant_id":    metadata.LegacyCarried(metadata.StringField("OwnerTenantID", "owner_tenant_id", "")),
	"key":                metadata.StringField("Key", "key", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"fallback_mode":      metadata.StringField("FallbackMode", "fallback_mode", ""),
	"fail_on_cycle":      metadata.BoolField("FailOnCycle", "fail_on_cycle", "true"),
	"current_version_id": metadata.NullableStringField("CurrentVersionID", "current_version_id"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
