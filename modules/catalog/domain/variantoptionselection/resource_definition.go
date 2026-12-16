package variantoptionselection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "variant_option_selections"

var ResourceDefinition = metadata.BaseResource("VariantOptionSelection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"axis_id":            metadata.UUIDField("AxisID", "axis_id", false),
	"axis_value_id":      metadata.UUIDField("AxisValueID", "axis_value_id", false),
	"variant_version_id": metadata.UUIDField("VariantVersionID", "variant_version_id", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
