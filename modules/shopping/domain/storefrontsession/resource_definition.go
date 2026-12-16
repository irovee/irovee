package storefrontsession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_sessions"

var ResourceDefinition = metadata.BaseResource("StorefrontSession", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"binding_id":        metadata.UUIDField("BindingID", "binding_id", false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"cart_id":           metadata.StringField("CartID", "cart_id", ""),
	"session_digest":    metadata.StringField("SessionDigest", "session_digest", ""),
	"actor_ref":         metadata.UUIDField("ActorRef", "actor_ref", false),
	"customer_ref":      metadata.StringField("CustomerRef", "customer_ref", ""),
	"customer_snapshot": metadata.JSONField("CustomerSnapshot", "customer_snapshot"),
	"guest_contact_ref": metadata.StringField("GuestContactRef", "guest_contact_ref", ""),
	"expires_at":        metadata.TimeField("ExpiresAt", "expires_at"),
	"last_seen_at":      metadata.TimeField("LastSeenAt", "last_seen_at"),
})
