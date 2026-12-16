package usageevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "usage_events"

var ResourceDefinition = metadata.BaseResource("UsageEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"dimensions":           metadata.JSONField("Dimensions", "dimensions"),
	"idempotency_key":      metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"meter_id":             metadata.UUIDField("MeterID", "meter_id", false),
	"occurred_at":          metadata.TimeField("OccurredAt", "occurred_at"),
	"quantity":             metadata.NumericField("Quantity", "quantity", false),
	"source_module":        metadata.StringField("SourceModule", "source_module", ""),
	"source_reference":     metadata.StringField("SourceReference", "source_reference", ""),
	"subscription_item_id": metadata.UUIDField("SubscriptionItemID", "subscription_item_id", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"customer_ref":         metadata.StringField("CustomerRef", "customer_ref", ""),
	"license_period_key":   metadata.StringField("LicensePeriodKey", "license_period_key", ""),
})
