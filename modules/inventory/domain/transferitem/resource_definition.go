package transferitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transfer_items"

var ResourceDefinition = metadata.BaseResource("TransferItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"inventory_item_id": metadata.StringField("InventoryItemID", "inventory_item_id", ""),
	"quantity":          metadata.BigIntField("Quantity", "quantity", false),
	"received_quantity": metadata.BigIntField("ReceivedQuantity", "received_quantity", false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"transfer_id":       metadata.StringField("TransferID", "transfer_id", ""),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
})
