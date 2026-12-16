package transferline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transfer_lines"

var ResourceDefinition = metadata.BaseResource("TransferLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"transfer_id":         metadata.UUIDField("TransferID", "transfer_id", false),
	"item_binding_id":     metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"requested_quantity":  metadata.NumericField("RequestedQuantity", "requested_quantity", false),
	"approved_quantity":   metadata.NumericField("ApprovedQuantity", "approved_quantity", false),
	"shipped_quantity":    metadata.NumericField("ShippedQuantity", "shipped_quantity", false),
	"received_quantity":   metadata.NumericField("ReceivedQuantity", "received_quantity", false),
	"rejected_quantity":   metadata.NumericField("RejectedQuantity", "rejected_quantity", false),
	"uom_id":              metadata.UUIDField("UomID", "uom_id", false),
	"stock_status_policy": metadata.NullableStringField("StockStatusPolicy", "stock_status_policy"),
	"lot_policy":          metadata.NullableStringField("LotPolicy", "lot_policy"),
	"status":              metadata.EnumField("Status", "status", []string{"open", "allocated", "shipped", "received", "closed", "disputed", "cancelled"}),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", true),
})
