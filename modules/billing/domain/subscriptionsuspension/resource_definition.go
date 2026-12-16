package subscriptionsuspension

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscription_suspensions"

var ResourceDefinition = metadata.BaseResource("SubscriptionSuspension", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"applied_status":  metadata.StringField("AppliedStatus", "applied_status", ""),
	"event_id":        metadata.UUIDField("EventID", "event_id", false),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
	"payment_id":      metadata.UUIDField("PaymentID", "payment_id", false),
	"prior_status":    metadata.StringField("PriorStatus", "prior_status", ""),
	"reason":          metadata.EnumField("Reason", "reason", []string{"refunded", "disputed"}),
	"subscription_id": metadata.UUIDField("SubscriptionID", "subscription_id", false),
})
