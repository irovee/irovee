package productoptionaxe

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_option_axes"

var ResourceDefinition = metadata.BaseResource("ProductOptionAxe", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"code":               metadata.StringField("Code", "code", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"position":           metadata.IntField("Position", "position", "0"),
	"product_version_id": metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"required":           metadata.BoolField("Required", "required", "true"),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
