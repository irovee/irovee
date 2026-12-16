package subscriptionitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subscription_items"

var ResourceDefinition = metadata.BaseResource("SubscriptionItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"included_quantity": metadata.NumericField("IncludedQuantity", "included_quantity", false),
	"metadata_json":     metadata.JSONField("MetadataJson", "metadata_json"),
	"plan_version_id":   metadata.UUIDField("PlanVersionID", "plan_version_id", false),
	"price_id":          metadata.UUIDField("PriceID", "price_id", false),
	"quantity":          metadata.NumericField("Quantity", "quantity", false),
	"subscription_id":   metadata.UUIDField("SubscriptionID", "subscription_id", false),
	"usage_meter_id":    metadata.UUIDField("UsageMeterID", "usage_meter_id", true),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
