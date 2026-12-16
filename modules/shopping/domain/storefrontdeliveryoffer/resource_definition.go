package storefrontdeliveryoffer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_delivery_offers"

var ResourceDefinition = metadata.BaseResource("StorefrontDeliveryOffer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"store_id":            metadata.StringField("StoreID", "store_id", ""),
	"cart_id":             metadata.StringField("CartID", "cart_id", ""),
	"shipping_option_ref": metadata.StringField("ShippingOptionRef", "shipping_option_ref", ""),
	"selection":           metadata.JSONField("Selection", "selection"),
	"selection_digest":    metadata.StringField("SelectionDigest", "selection_digest", ""),
	"status":              metadata.EnumField("Status", "status", []string{"offered", "selected", "expired", "withdrawn"}),
	"expires_at":          metadata.TimeField("ExpiresAt", "expires_at"),
})
