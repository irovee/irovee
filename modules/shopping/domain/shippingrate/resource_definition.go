package shippingrate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipping_rates"

var ResourceDefinition = metadata.BaseResource("ShippingRate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"store_id":           metadata.StringField("StoreID", "store_id", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"handle":             metadata.StringField("Handle", "handle", ""),
	"price_cents":        metadata.BigIntField("PriceCents", "price_cents", false),
	"min_subtotal_cents": metadata.BigIntField("MinSubtotalCents", "min_subtotal_cents", false),
	"max_subtotal_cents": metadata.BigIntField("MaxSubtotalCents", "max_subtotal_cents", false),
	"countries":          metadata.JSONField("Countries", "countries"),
	"provinces":          metadata.JSONField("Provinces", "provinces"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
})
