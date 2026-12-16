package rewardgrant

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reward_grants"

var ResourceDefinition = metadata.BaseResource("RewardGrant", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"entitlement_ref": metadata.NullableStringField("EntitlementRef", "entitlement_ref"),
	"expires_at":      metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"member_id":       metadata.UUIDField("MemberID", "member_id", false),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"reward_code":     metadata.StringField("RewardCode", "reward_code", ""),
	"status":          metadata.EnumField("Status", "status", []string{"available", "reserved", "redeemed", "expired", "revoked"}),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
