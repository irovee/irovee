package inventorytransfer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "inventory_transfers"

var ResourceDefinition = metadata.BaseResource("InventoryTransfer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"transfer_number":    metadata.StringField("TransferNumber", "transfer_number", ""),
	"from_node_id":       metadata.UUIDField("FromNodeID", "from_node_id", false),
	"to_node_id":         metadata.UUIDField("ToNodeID", "to_node_id", false),
	"route_id":           metadata.UUIDField("RouteID", "route_id", true),
	"transfer_type":      metadata.StringField("TransferType", "transfer_type", ""),
	"requested_at":       metadata.TimeField("RequestedAt", "requested_at"),
	"planned_ship_at":    metadata.NullableTimeField("PlannedShipAt", "planned_ship_at"),
	"planned_receive_at": metadata.NullableTimeField("PlannedReceiveAt", "planned_receive_at"),
	"priority":           metadata.IntField("Priority", "priority", "0"),
	"status":             metadata.EnumField("Status", "status", []string{"open", "in_transit", "received", "disputed", "cancelled"}),
	"source_ref":         metadata.UUIDField("SourceRef", "source_ref", true),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", true),
})
