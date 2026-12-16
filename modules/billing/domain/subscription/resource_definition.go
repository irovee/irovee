package subscription

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscriptions"

var ResourceDefinition = metadata.BaseResource("Subscription", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"beneficiary_ref":      metadata.NullableStringField("BeneficiaryRef", "beneficiary_ref"),
	"billing_customer_id":  metadata.UUIDField("BillingCustomerID", "billing_customer_id", false),
	"cancel_at_period_end": metadata.BoolField("CancelAtPeriodEnd", "cancel_at_period_end", "false"),
	"currency":             metadata.StringField("Currency", "currency", ""),
	"current_period_end":   metadata.NullableTimeField("CurrentPeriodEnd", "current_period_end"),
	"current_period_start": metadata.NullableTimeField("CurrentPeriodStart", "current_period_start"),
	"merchant_account_ref": metadata.StringField("MerchantAccountRef", "merchant_account_ref", ""),
	"merchant_mode":        metadata.EnumField("MerchantMode", "merchant_mode", []string{"tenant_direct", "platform_merchant"}),
	"status":               metadata.EnumField("Status", "status", []string{"trialing", "active", "past_due", "paused", "canceled", "expired"}),
	"subscription_key":     metadata.StringField("SubscriptionKey", "subscription_key", ""),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"commercial_snapshot":  metadata.JSONField("CommercialSnapshot", "commercial_snapshot"),
	"entitlement_snapshot": metadata.JSONField("EntitlementSnapshot", "entitlement_snapshot"),
	"offer_version_ref":    metadata.UUIDField("OfferVersionRef", "offer_version_ref", true),
})
