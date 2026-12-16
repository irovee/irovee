package fulfillment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fulfillments"

var ResourceDefinition = metadata.BaseResource("Fulfillment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"delivered_at":     metadata.NullableTimeField("DeliveredAt", "delivered_at"),
	"location_id":      metadata.NullableStringField("LocationID", "location_id"),
	"order_id":         metadata.StringField("OrderID", "order_id", ""),
	"shipped_at":       metadata.NullableTimeField("ShippedAt", "shipped_at"),
	"status":           metadata.StringField("Status", "status", ""),
	"store_id":         metadata.StringField("StoreID", "store_id", ""),
	"tracking_company": metadata.NullableStringField("TrackingCompany", "tracking_company"),
	"tracking_number":  metadata.NullableStringField("TrackingNumber", "tracking_number"),
	"tracking_url":     metadata.NullableStringField("TrackingUrl", "tracking_url"),
	"created_by":       metadata.TextField("CreatedBy", "created_by"),
	"updated_by":       metadata.TextField("UpdatedBy", "updated_by"),
})
