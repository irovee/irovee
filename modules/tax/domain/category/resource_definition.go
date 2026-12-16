package category

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "categories"

var ResourceDefinition = metadata.BaseResource("Category", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"code":       metadata.StringField("Code", "code", ""),
	"kind":       metadata.EnumField("Kind", "kind", []string{"merchandise", "shipping", "digital", "service", "all"}),
	"name":       metadata.StringField("Name", "name", ""),
	"status":     metadata.EnumField("Status", "status", []string{"active", "inactive"}),
	"created_by": metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by": metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
