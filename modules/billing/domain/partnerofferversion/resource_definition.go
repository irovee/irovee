package partnerofferversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_offer_versions"

var ResourceDefinition = metadata.BaseResource("PartnerOfferVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"billing_interval":     metadata.EnumField("BillingInterval", "billing_interval", []string{"one_time", "day", "week", "month", "year", "custom"}),
	"capability_bundle":    metadata.JSONField("CapabilityBundle", "capability_bundle"),
	"commercial_snapshot":  metadata.JSONField("CommercialSnapshot", "commercial_snapshot"),
	"discount_terms":       metadata.JSONField("DiscountTerms", "discount_terms"),
	"effective_from":       metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_until":      metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"entitlement_snapshot": metadata.JSONField("EntitlementSnapshot", "entitlement_snapshot"),
	"interval_count":       metadata.IntField("IntervalCount", "interval_count", "1"),
	"offer_id":             metadata.UUIDField("OfferID", "offer_id", false),
	"public_slug":          metadata.StringField("PublicSlug", "public_slug", ""),
	"published_at":         metadata.TimeField("PublishedAt", "published_at"),
	"retail_amount_minor":  metadata.BigIntField("RetailAmountMinor", "retail_amount_minor", false),
	"retail_currency":      metadata.StringField("RetailCurrency", "retail_currency", ""),
	"status":               metadata.EnumField("Status", "status", []string{"published", "retired"}),
	"trial_days":           metadata.IntField("TrialDays", "trial_days", "0"),
	"version":              metadata.IntField("Version", "version", ""),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"idempotency_key":      metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_digest":       metadata.StringField("RequestDigest", "request_digest", ""),
	"public_package_name":  metadata.StringField("PublicPackageName", "public_package_name", ""),
	"public_product_name":  metadata.StringField("PublicProductName", "public_product_name", ""),
	"commercial_model":     metadata.StringField("CommercialModel", "commercial_model", ""),
})
