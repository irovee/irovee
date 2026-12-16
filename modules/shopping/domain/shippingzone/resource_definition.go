package shippingzone

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipping_zones"

var ResourceDefinition = metadata.BaseResource("ShippingZone", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"store_id":   metadata.StringField("StoreID", "store_id", ""),
	"name":       metadata.StringField("Name", "name", ""),
	"countries":  metadata.JSONField("Countries", "countries"),
	"provinces":  metadata.JSONField("Provinces", "provinces"),
	"active":     metadata.BoolField("Active", "active", "true"),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
})
