package shippingzone

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipping_zones"

var ResourceDefinition = metadata.BaseResource("ShippingZone", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"active":     metadata.BoolField("Active", "active", "true"),
	"countries":  metadata.JSONField("Countries", "countries"),
	"name":       metadata.StringField("Name", "name", ""),
	"provinces":  metadata.JSONField("Provinces", "provinces"),
	"store_id":   metadata.StringField("StoreID", "store_id", ""),
	"created_by": metadata.TextField("CreatedBy", "created_by"),
	"updated_by": metadata.TextField("UpdatedBy", "updated_by"),
})
