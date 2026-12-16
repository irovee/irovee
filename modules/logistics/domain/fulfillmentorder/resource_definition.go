package fulfillmentorder

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fulfillment_orders"

var ResourceDefinition = metadata.BaseResource("FulfillmentOrder", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"closed_at":      metadata.NullableTimeField("ClosedAt", "closed_at"),
	"location_id":    metadata.StringField("LocationID", "location_id", ""),
	"order_id":       metadata.StringField("OrderID", "order_id", ""),
	"request_status": metadata.StringField("RequestStatus", "request_status", ""),
	"scheduled_at":   metadata.NullableTimeField("ScheduledAt", "scheduled_at"),
	"status":         metadata.StringField("Status", "status", ""),
	"store_id":       metadata.StringField("StoreID", "store_id", ""),
	"created_by":     metadata.TextField("CreatedBy", "created_by"),
	"updated_by":     metadata.TextField("UpdatedBy", "updated_by"),
})
