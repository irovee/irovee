package shippingprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipping_profiles"

var ResourceDefinition = metadata.BaseResource("ShippingProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"store_id":   metadata.StringField("StoreID", "store_id", ""),
	"name":       metadata.StringField("Name", "name", ""),
	"handle":     metadata.StringField("Handle", "handle", ""),
	"is_default": metadata.BoolField("IsDefault", "is_default", "false"),
	"active":     metadata.BoolField("Active", "active", "true"),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
})
