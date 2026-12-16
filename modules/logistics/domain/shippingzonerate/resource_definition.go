package shippingzonerate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipping_zone_rates"

var ResourceDefinition = metadata.BaseResource("ShippingZoneRate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"active":              metadata.BoolField("Active", "active", "true"),
	"handle":              metadata.StringField("Handle", "handle", ""),
	"max_subtotal_cents":  metadata.BigIntField("MaxSubtotalCents", "max_subtotal_cents", false),
	"min_subtotal_cents":  metadata.BigIntField("MinSubtotalCents", "min_subtotal_cents", false),
	"name":                metadata.StringField("Name", "name", ""),
	"price_cents":         metadata.BigIntField("PriceCents", "price_cents", false),
	"shipping_profile_id": metadata.NullableStringField("ShippingProfileID", "shipping_profile_id"),
	"store_id":            metadata.StringField("StoreID", "store_id", ""),
	"zone_id":             metadata.StringField("ZoneID", "zone_id", ""),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
})
