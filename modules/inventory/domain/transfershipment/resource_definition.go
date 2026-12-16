package transfershipment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transfer_shipments"

var ResourceDefinition = metadata.BaseResource("TransferShipment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"transfer_id":          metadata.UUIDField("TransferID", "transfer_id", false),
	"shipping_shipment_id": metadata.UUIDField("ShippingShipmentID", "shipping_shipment_id", true),
	"shipped_at":           metadata.NullableTimeField("ShippedAt", "shipped_at"),
	"from_node_id":         metadata.UUIDField("FromNodeID", "from_node_id", false),
	"in_transit_node_id":   metadata.UUIDField("InTransitNodeID", "in_transit_node_id", true),
	"status":               metadata.EnumField("Status", "status", []string{"open", "in_transit", "delivered", "disputed", "closed"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", true),
})
