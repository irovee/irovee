package subscriptionentitlementrevision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscription_entitlement_revisions"

var ResourceDefinition = metadata.BaseResource("SubscriptionEntitlementRevision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"subscription_id":      metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"amendment_id":         metadata.UUIDField("AmendmentID", "amendment_id", false),
	"offer_version_ref":    metadata.UUIDField("OfferVersionRef", "offer_version_ref", false),
	"entitlement_snapshot": metadata.JSONField("EntitlementSnapshot", "entitlement_snapshot"),
	"activated_at":         metadata.TimeField("ActivatedAt", "activated_at"),
})
