package stockidentity

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "stock_identities"

var ResourceDefinition = metadata.BaseResource("StockIdentity", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"item_binding_id":      metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"node_id":              metadata.UUIDField("NodeID", "node_id", false),
	"stocking_position_id": metadata.UUIDField("StockingPositionID", "stocking_position_id", true),
	"lot_id":               metadata.UUIDField("LotID", "lot_id", true),
	"serial_id":            metadata.UUIDField("SerialID", "serial_id", true),
	"stock_status_id":      metadata.UUIDField("StockStatusID", "stock_status_id", false),
	"condition_id":         metadata.UUIDField("ConditionID", "condition_id", true),
	"ownership_type_id":    metadata.UUIDField("OwnershipTypeID", "ownership_type_id", true),
	"owner_party_id":       metadata.UUIDField("OwnerPartyID", "owner_party_id", true),
	"project_id":           metadata.UUIDField("ProjectID", "project_id", true),
	"cost_group_id":        metadata.UUIDField("CostGroupID", "cost_group_id", true),
	"dimensional_hash":     metadata.StringField("DimensionalHash", "dimensional_hash", ""),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", true),
})
