package reservationallocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reservation_allocations"

var ResourceDefinition = metadata.BaseResource("ReservationAllocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"group_id":        metadata.UUIDField("GroupID", "group_id", false),
	"demand_id":       metadata.UUIDField("DemandID", "demand_id", false),
	"item_binding_id": metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"node_id":         metadata.UUIDField("NodeID", "node_id", false),
	"lot_id":          metadata.UUIDField("LotID", "lot_id", true),
	"serial_id":       metadata.UUIDField("SerialID", "serial_id", true),
	"quantity":        metadata.NumericField("Quantity", "quantity", false),
	"uom_id":          metadata.UUIDField("UomID", "uom_id", false),
	"status":          metadata.EnumField("Status", "status", []string{"reserved", "confirmed", "released", "expired", "rejected"}),
	"expires_at":      metadata.TimeField("ExpiresAt", "expires_at"),
	"release_reason":  metadata.NullableStringField("ReleaseReason", "release_reason"),
})
