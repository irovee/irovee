package entitlementrevisiondelivery

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "entitlement_revision_deliveries"

var ResourceDefinition = metadata.BaseResource("EntitlementRevisionDelivery", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"revision_id":     metadata.UUIDField("RevisionID", "revision_id", false),
	"subscription_id": metadata.UUIDField("SubscriptionID", "subscription_id", false),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":       metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"product_key":       metadata.StringField("ProductKey", "product_key", ""),
	"prior_snapshot":    metadata.JSONField("PriorSnapshot", "prior_snapshot"),
	"target_snapshot":   metadata.JSONField("TargetSnapshot", "target_snapshot"),
	"offer_version_ref": metadata.UUIDField("OfferVersionRef", "offer_version_ref", false),
	"state":             metadata.EnumField("State", "state", []string{"pending", "running", "delivered", "failed"}),
	"attempts":          metadata.IntField("Attempts", "attempts", "0"),
	"lease_owner":       metadata.NullableStringField("LeaseOwner", "lease_owner"),
	"lease_until":       metadata.NullableTimeField("LeaseUntil", "lease_until"),
	"receipt_json":      metadata.JSONField("ReceiptJson", "receipt_json"),
	"error_message":     metadata.NullableStringField("ErrorMessage", "error_message"),
})
