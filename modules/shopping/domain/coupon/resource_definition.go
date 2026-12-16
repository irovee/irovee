package coupon

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "coupons"

var ResourceDefinition = metadata.BaseResource("Coupon", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"policy_id":           metadata.UUIDField("PolicyID", "policy_id", false),
	"code_hash":           metadata.StringField("CodeHash", "code_hash", ""),
	"status":              metadata.EnumField("Status", "status", []string{"active", "disabled", "exhausted"}),
	"maximum_redemptions": metadata.BigIntField("MaximumRedemptions", "maximum_redemptions", true),
	"redemption_count":    metadata.BigIntField("RedemptionCount", "redemption_count", false),
	"starts_at":           metadata.TimeField("StartsAt", "starts_at"),
	"ends_at":             metadata.NullableTimeField("EndsAt", "ends_at"),
})
