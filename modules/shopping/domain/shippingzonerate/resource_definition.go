package shippingzonerate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipping_zone_rates"

var ResourceDefinition = metadata.BaseResource("ShippingZoneRate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"store_id":            metadata.StringField("StoreID", "store_id", ""),
	"zone_id":             metadata.StringField("ZoneID", "zone_id", ""),
	"shipping_profile_id": metadata.NullableStringField("ShippingProfileID", "shipping_profile_id"),
	"name":                metadata.StringField("Name", "name", ""),
	"handle":              metadata.StringField("Handle", "handle", ""),
	"price_cents":         metadata.BigIntField("PriceCents", "price_cents", false),
	"min_subtotal_cents":  metadata.BigIntField("MinSubtotalCents", "min_subtotal_cents", false),
	"max_subtotal_cents":  metadata.BigIntField("MaxSubtotalCents", "max_subtotal_cents", false),
	"active":              metadata.BoolField("Active", "active", "true"),
	"created_by":          metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":          metadata.NullableStringField("UpdatedBy", "updated_by"),
})
