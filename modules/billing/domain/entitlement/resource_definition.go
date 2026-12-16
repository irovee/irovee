package entitlement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "entitlements"

var ResourceDefinition = metadata.BaseResource("Entitlement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"consumed_quantity": metadata.NumericField("ConsumedQuantity", "consumed_quantity", false),
	"effective_from":    metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_until":   metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"entitlement_key":   metadata.StringField("EntitlementKey", "entitlement_key", ""),
	"status":            metadata.EnumField("Status", "status", []string{"active", "suspended", "expired", "revoked"}),
	"subscription_id":   metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"value_json":        metadata.JSONField("ValueJson", "value_json"),
	"value_type":        metadata.EnumField("ValueType", "value_type", []string{"boolean", "quantity", "text", "json"}),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
