package fulfillment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fulfillments"

var ResourceDefinition = metadata.BaseResource("Fulfillment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"store_id":         metadata.StringField("StoreID", "store_id", ""),
	"order_id":         metadata.StringField("OrderID", "order_id", ""),
	"status":           metadata.StringField("Status", "status", ""),
	"tracking_company": metadata.NullableStringField("TrackingCompany", "tracking_company"),
	"tracking_number":  metadata.NullableStringField("TrackingNumber", "tracking_number"),
	"tracking_url":     metadata.NullableStringField("TrackingUrl", "tracking_url"),
	"location_id":      metadata.NullableStringField("LocationID", "location_id"),
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
	"shipped_at":       metadata.NullableTimeField("ShippedAt", "shipped_at"),
	"delivered_at":     metadata.NullableTimeField("DeliveredAt", "delivered_at"),
})
