package partnerprovisioningrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_provisioning_requests"

var ResourceDefinition = metadata.BaseResource("PartnerProvisioningRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"admin_email":           metadata.StringField("AdminEmail", "admin_email", ""),
	"admin_name":            metadata.StringField("AdminName", "admin_name", ""),
	"brand_snapshot":        metadata.JSONField("BrandSnapshot", "brand_snapshot"),
	"checkout_id":           metadata.UUIDField("CheckoutID", "checkout_id", false),
	"customer_name":         metadata.StringField("CustomerName", "customer_name", ""),
	"customer_slug":         metadata.StringField("CustomerSlug", "customer_slug", ""),
	"entitlement_snapshot":  metadata.JSONField("EntitlementSnapshot", "entitlement_snapshot"),
	"last_payment_event_id": metadata.UUIDField("LastPaymentEventID", "last_payment_event_id", true),
	"offer_version_ref":     metadata.UUIDField("OfferVersionRef", "offer_version_ref", false),
	// legacy: carried-over partner_ref (descriptor/reference, not a scope discriminator).
	"partner_ref":       metadata.LegacyCarried(metadata.StringField("PartnerRef", "partner_ref", "")),
	"payment_intent_id": metadata.UUIDField("PaymentIntentID", "payment_intent_id", false),
	"product_key":       metadata.EnumField("ProductKey", "product_key", []string{"school", "real_estate", "erp", "shopping", "site", "pebbleauth", "realestate", "algotrade"}),
	"requested_domain":  metadata.NullableStringField("RequestedDomain", "requested_domain"),
	"saga_run_id":       metadata.UUIDField("SagaRunID", "saga_run_id", true),
	"status":            metadata.EnumField("Status", "status", []string{"pending_payment", "payment_unknown", "payment_failed", "provisioning", "provisioned", "suspended", "failed"}),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"subscription_id":   metadata.UUIDField("SubscriptionID", "subscription_id", true),
	"payment_id":        metadata.UUIDField("PaymentID", "payment_id", true),
	"request_digest":    metadata.StringField("RequestDigest", "request_digest", ""),
	"projection_digest": metadata.NullableStringField("ProjectionDigest", "projection_digest"),
	"application_id":    metadata.UUIDField("ApplicationID", "application_id", true),
	"application_slug":  metadata.NullableStringField("ApplicationSlug", "application_slug"),
})
