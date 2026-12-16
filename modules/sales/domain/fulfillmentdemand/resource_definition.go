package fulfillmentdemand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fulfillment_demands"

var ResourceDefinition = metadata.BaseResource("FulfillmentDemand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"order_id":             metadata.UUIDField("OrderID", "order_id", false),
	"allocation_demand_id": metadata.UUIDField("AllocationDemandID", "allocation_demand_id", true),
	"order_version":        metadata.BigIntField("OrderVersion", "order_version", false),
	"ship_to_json":         metadata.JSONField("ShipToJson", "ship_to_json"),
	"line_quantities":      metadata.JSONField("LineQuantities", "line_quantities"),
	"status":               metadata.EnumField("Status", "status", []string{"pending", "accepted", "partial", "fulfilled", "failed", "cancelled"}),
})
