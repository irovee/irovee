package fulfillmentorder

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fulfillment_orders"

var ResourceDefinition = metadata.BaseResource("FulfillmentOrder", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"store_id":       metadata.StringField("StoreID", "store_id", ""),
	"order_id":       metadata.StringField("OrderID", "order_id", ""),
	"location_id":    metadata.StringField("LocationID", "location_id", ""),
	"status":         metadata.StringField("Status", "status", ""),
	"request_status": metadata.StringField("RequestStatus", "request_status", ""),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"scheduled_at":   metadata.NullableTimeField("ScheduledAt", "scheduled_at"),
	"closed_at":      metadata.NullableTimeField("ClosedAt", "closed_at"),
})
