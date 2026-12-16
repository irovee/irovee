package productoptionaxisvalue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_option_axis_values"

var ResourceDefinition = metadata.BaseResource("ProductOptionAxisValue", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"axis_id":    metadata.UUIDField("AxisID", "axis_id", false),
	"code":       metadata.StringField("Code", "code", ""),
	"label":      metadata.StringField("Label", "label", ""),
	"position":   metadata.IntField("Position", "position", "0"),
	"created_by": metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by": metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
