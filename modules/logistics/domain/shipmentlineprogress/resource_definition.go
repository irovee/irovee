package shipmentlineprogress

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_line_progress"

var ResourceDefinition = metadata.BaseResource("ShipmentLineProgress", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"shipment_id":         metadata.UUIDField("ShipmentID", "shipment_id", false),
	"order_line_id":       metadata.UUIDField("OrderLineID", "order_line_id", false),
	"ordered_quantity":    metadata.BigIntField("OrderedQuantity", "ordered_quantity", false),
	"capture_total_minor": metadata.BigIntField("CaptureTotalMinor", "capture_total_minor", false),
	"dispatched_quantity": metadata.BigIntField("DispatchedQuantity", "dispatched_quantity", false),
	"delivered_quantity":  metadata.BigIntField("DeliveredQuantity", "delivered_quantity", false),
	"returned_quantity":   metadata.BigIntField("ReturnedQuantity", "returned_quantity", false),
})
