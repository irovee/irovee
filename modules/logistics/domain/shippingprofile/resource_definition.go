package shippingprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipping_profiles"

var ResourceDefinition = metadata.BaseResource("ShippingProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"active":     metadata.BoolField("Active", "active", "true"),
	"handle":     metadata.StringField("Handle", "handle", ""),
	"is_default": metadata.BoolField("IsDefault", "is_default", "false"),
	"name":       metadata.StringField("Name", "name", ""),
	"store_id":   metadata.StringField("StoreID", "store_id", ""),
	"created_by": metadata.TextField("CreatedBy", "created_by"),
	"updated_by": metadata.TextField("UpdatedBy", "updated_by"),
})
