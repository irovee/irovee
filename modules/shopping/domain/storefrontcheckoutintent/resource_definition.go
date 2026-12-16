package storefrontcheckoutintent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_checkout_intents"

var ResourceDefinition = metadata.BaseResource("StorefrontCheckoutIntent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"session_id":         metadata.UUIDField("SessionID", "session_id", false),
	"cart_id":            metadata.StringField("CartID", "cart_id", ""),
	"checkout_id":        metadata.UUIDField("CheckoutID", "checkout_id", true),
	"checkout_ref":       metadata.StringField("CheckoutRef", "checkout_ref", ""),
	"mode":               metadata.EnumField("Mode", "mode", []string{"guest", "customer", "b2b"}),
	"state":              metadata.StringField("State", "state", ""),
	"address_selection":  metadata.JSONField("AddressSelection", "address_selection"),
	"payment_selection":  metadata.JSONField("PaymentSelection", "payment_selection"),
	"delivery_selection": metadata.JSONField("DeliverySelection", "delivery_selection"),
	"purchase_order":     metadata.JSONField("PurchaseOrder", "purchase_order"),
	"version":            metadata.BigIntField("Version", "version", false),
	"expires_at":         metadata.TimeField("ExpiresAt", "expires_at"),
	"submitted_at":       metadata.NullableTimeField("SubmittedAt", "submitted_at"),
})
