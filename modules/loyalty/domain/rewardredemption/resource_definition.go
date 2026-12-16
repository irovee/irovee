package rewardredemption

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reward_redemptions"

var ResourceDefinition = metadata.BaseResource("RewardRedemption", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"grant_id":        metadata.UUIDField("GrantID", "grant_id", false),
	"member_id":       metadata.UUIDField("MemberID", "member_id", false),
	"order_ref":       metadata.StringField("OrderRef", "order_ref", ""),
	"reward_line_ref": metadata.StringField("RewardLineRef", "reward_line_ref", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"request_digest":  metadata.StringField("RequestDigest", "request_digest", ""),
	"status":          metadata.EnumField("Status", "status", []string{"redeemed"}),
})
