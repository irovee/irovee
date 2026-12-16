package movementprojectiondelta

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "movement_projection_deltas"

var ResourceDefinition = metadata.BaseResource("MovementProjectionDelta", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"transaction_id":    metadata.UUIDField("TransactionID", "transaction_id", false),
	"item_binding_id":   metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"node_id":           metadata.UUIDField("NodeID", "node_id", false),
	"on_hand_delta":     metadata.NumericField("OnHandDelta", "on_hand_delta", false),
	"available_delta":   metadata.NumericField("AvailableDelta", "available_delta", false),
	"promiseable_delta": metadata.NumericField("PromiseableDelta", "promiseable_delta", false),
	"allocated_delta":   metadata.NumericField("AllocatedDelta", "allocated_delta", false),
	"in_transit_delta":  metadata.NumericField("InTransitDelta", "in_transit_delta", false),
	"unavailable_delta": metadata.NumericField("UnavailableDelta", "unavailable_delta", false),
})
