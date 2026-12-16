package promotionpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "promotion_policies"

var ResourceDefinition = metadata.BaseResource("PromotionPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"policy_version_ref": metadata.StringField("PolicyVersionRef", "policy_version_ref", ""),
	"discount_type":      metadata.EnumField("DiscountType", "discount_type", []string{"fixed", "percentage"}),
	"discount_value":     metadata.BigIntField("DiscountValue", "discount_value", false),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
	"starts_at":          metadata.TimeField("StartsAt", "starts_at"),
	"ends_at":            metadata.NullableTimeField("EndsAt", "ends_at"),
})
