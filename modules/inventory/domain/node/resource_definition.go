package node

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "nodes"

var ResourceDefinition = metadata.BaseResource("Node", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"network_id":            metadata.UUIDField("NetworkID", "network_id", false),
	"facility_id":           metadata.UUIDField("FacilityID", "facility_id", true),
	"warehouse_location_id": metadata.UUIDField("WarehouseLocationID", "warehouse_location_id", true),
	"code":                  metadata.StringField("Code", "code", ""),
	"name":                  metadata.StringField("Name", "name", ""),
	"node_type":             metadata.EnumField("NodeType", "node_type", []string{"node", "facility", "warehouse", "zone", "bin", "virtual"}),
	"parent_node_id":        metadata.UUIDField("ParentNodeID", "parent_node_id", true),
	"timezone":              metadata.TextField("Timezone", "timezone"),
	"inventory_managed":     metadata.BoolField("InventoryManaged", "inventory_managed", "true"),
	"virtual_node":          metadata.BoolField("VirtualNode", "virtual_node", "false"),
	"transit_node":          metadata.BoolField("TransitNode", "transit_node", "false"),
	"status":                metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", true),
})
