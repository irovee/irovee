package shippingrate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipping_rates"

var ResourceDefinition = metadata.BaseResource("ShippingRate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"countries":          metadata.JSONField("Countries", "countries"),
	"handle":             metadata.StringField("Handle", "handle", ""),
	"max_subtotal_cents": metadata.BigIntField("MaxSubtotalCents", "max_subtotal_cents", false),
	"min_subtotal_cents": metadata.BigIntField("MinSubtotalCents", "min_subtotal_cents", false),
	"name":               metadata.StringField("Name", "name", ""),
	"price_cents":        metadata.BigIntField("PriceCents", "price_cents", false),
	"provinces":          metadata.JSONField("Provinces", "provinces"),
	"status":             metadata.StringField("Status", "status", ""),
	"store_id":           metadata.StringField("StoreID", "store_id", ""),
	"created_by":         metadata.TextField("CreatedBy", "created_by"),
	"updated_by":         metadata.TextField("UpdatedBy", "updated_by"),
})
