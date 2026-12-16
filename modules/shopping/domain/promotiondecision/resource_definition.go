package promotiondecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "promotion_decisions"

var ResourceDefinition = metadata.BaseResource("PromotionDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"cart_id":            metadata.StringField("CartID", "cart_id", ""),
	"coupon_id":          metadata.UUIDField("CouponID", "coupon_id", true),
	"cart_version":       metadata.BigIntField("CartVersion", "cart_version", false),
	"policy_version_ref": metadata.StringField("PolicyVersionRef", "policy_version_ref", ""),
	"coupon_code_hash":   metadata.StringField("CouponCodeHash", "coupon_code_hash", ""),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"discount_minor":     metadata.BigIntField("DiscountMinor", "discount_minor", false),
	"decision_digest":    metadata.StringField("DecisionDigest", "decision_digest", ""),
	"idempotency_key":    metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"decided_at":         metadata.TimeField("DecidedAt", "decided_at"),
})
