package shipmentcaptureallocationline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_capture_allocation_lines"

var ResourceDefinition = metadata.BaseResource("ShipmentCaptureAllocationLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"allocation_id":            metadata.UUIDField("AllocationID", "allocation_id", false),
	"order_line_id":            metadata.UUIDField("OrderLineID", "order_line_id", false),
	"ordered_quantity":         metadata.BigIntField("OrderedQuantity", "ordered_quantity", false),
	"authorized_capture_minor": metadata.BigIntField("AuthorizedCaptureMinor", "authorized_capture_minor", false),
})
