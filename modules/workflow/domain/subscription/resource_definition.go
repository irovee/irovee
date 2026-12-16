package subscription

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscriptions"

var ResourceDefinition = metadata.BaseResource("Subscription", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"instance_id":       metadata.NullableStringField("InstanceID", "instance_id"),
	"token_id":          metadata.NullableStringField("TokenID", "token_id"),
	"subscription_type": metadata.StringField("SubscriptionType", "subscription_type", ""),
	"event_type":        metadata.NullableStringField("EventType", "event_type"),
	"correlation_key":   metadata.NullableStringField("CorrelationKey", "correlation_key"),
	"due_at":            metadata.NullableTimeField("DueAt", "due_at"),
	"status":            metadata.StringField("Status", "status", ""),
	"consumed_at":       metadata.NullableTimeField("ConsumedAt", "consumed_at"),
})
