package subscriptioncancellation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscription_cancellations"

var ResourceDefinition = metadata.BaseResource("SubscriptionCancellation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"command_id":      metadata.UUIDField("CommandID", "command_id", false),
	"effective_at":    metadata.TimeField("EffectiveAt", "effective_at"),
	"reason":          metadata.StringField("Reason", "reason", ""),
	"status":          metadata.EnumField("Status", "status", []string{"scheduled", "applied", "revoked"}),
	"subscription_id": metadata.UUIDField("SubscriptionID", "subscription_id", false),
})
