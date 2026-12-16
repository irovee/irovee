package productcategoryassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_category_assignments"

var ResourceDefinition = metadata.BaseResource("ProductCategoryAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"category_version_id": metadata.UUIDField("CategoryVersionID", "category_version_id", false),
	"primary":             metadata.BoolField("Primary", "primary", "false"),
	"product_version_id":  metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
