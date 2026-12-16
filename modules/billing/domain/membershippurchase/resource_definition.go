package membershippurchase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "membership_purchases"

var ResourceDefinition = metadata.BaseResource("MembershipPurchase", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"purchase_ref":            metadata.StringField("PurchaseRef", "purchase_ref", ""),
	"idempotency_key":         metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_digest":          metadata.StringField("RequestDigest", "request_digest", ""),
	"customer_ref":            metadata.StringField("CustomerRef", "customer_ref", ""),
	"subject_ref":             metadata.StringField("SubjectRef", "subject_ref", ""),
	"plan_ref":                metadata.StringField("PlanRef", "plan_ref", ""),
	"price_minor":             metadata.BigIntField("PriceMinor", "price_minor", false),
	"currency":                metadata.StringField("Currency", "currency", ""),
	"payment_ref":             metadata.StringField("PaymentRef", "payment_ref", ""),
	"outcome":                 metadata.EnumField("Outcome", "outcome", []string{"pending", "paid", "failed", "unknown", "revoked"}),
	"term_ref":                metadata.StringField("TermRef", "term_ref", ""),
	"subscription_id":         metadata.UUIDField("SubscriptionID", "subscription_id", true),
	"entitlement_id":          metadata.UUIDField("EntitlementID", "entitlement_id", true),
	"reconciliation_required": metadata.BoolField("ReconciliationRequired", "reconciliation_required", "false"),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"term_kind":               metadata.EnumField("TermKind", "term_kind", []string{"monthly", "weekly", "daily", "lifetime"}),
	"credit_minor":            metadata.BigIntField("CreditMinor", "credit_minor", false),
	"timezone":                metadata.StringField("Timezone", "timezone", ""),
})
