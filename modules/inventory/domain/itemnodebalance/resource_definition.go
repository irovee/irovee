package itemnodebalance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "item_node_balances"

var ResourceDefinition = metadata.BaseResource("ItemNodeBalance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"item_binding_id":      metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"node_id":              metadata.UUIDField("NodeID", "node_id", false),
	"on_hand_quantity":     metadata.NumericField("OnHandQuantity", "on_hand_quantity", false),
	"reserved_quantity":    metadata.NumericField("ReservedQuantity", "reserved_quantity", false),
	"allocated_quantity":   metadata.NumericField("AllocatedQuantity", "allocated_quantity", false),
	"unavailable_quantity": metadata.NumericField("UnavailableQuantity", "unavailable_quantity", false),
	"in_transit_quantity":  metadata.NumericField("InTransitQuantity", "in_transit_quantity", false),
	"incoming_quantity":    metadata.NumericField("IncomingQuantity", "incoming_quantity", false),
	"available_quantity":   metadata.NumericField("AvailableQuantity", "available_quantity", false),
	"promiseable_quantity": metadata.NumericField("PromiseableQuantity", "promiseable_quantity", false),
	"projection_version":   metadata.BigIntField("ProjectionVersion", "projection_version", false),
})
