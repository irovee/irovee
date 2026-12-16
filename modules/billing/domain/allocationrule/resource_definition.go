package allocationrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allocation_rules"

var ResourceDefinition = metadata.BaseResource("AllocationRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"created_by": metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by": metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
