package orderaccessbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_access_bindings"

var ResourceDefinition = metadata.BaseResource("OrderAccessBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"order_id":             metadata.UUIDField("OrderID", "order_id", false),
	"order_ref":            metadata.StringField("OrderRef", "order_ref", ""),
	"customer_ref":         metadata.StringField("CustomerRef", "customer_ref", ""),
	"guest_session_digest": metadata.StringField("GuestSessionDigest", "guest_session_digest", ""),
	"source_checkout_id":   metadata.UUIDField("SourceCheckoutID", "source_checkout_id", false),
	"status":               metadata.EnumField("Status", "status", []string{"active", "revoked"}),
})
