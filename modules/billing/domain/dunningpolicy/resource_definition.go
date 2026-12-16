package dunningpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "dunning_policies"

var ResourceDefinition = metadata.BaseResource("DunningPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"code":              metadata.NullableStringField("Code", "code"),
	"status":            metadata.NullableStringField("Status", "status"),
	"active_version_id": metadata.UUIDField("ActiveVersionID", "active_version_id", true),
})
