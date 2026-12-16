package expectedreceiptline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "expected_receipt_lines"

var ResourceDefinition = metadata.BaseResource("ExpectedReceiptLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"expected_receipt_id":  metadata.UUIDField("ExpectedReceiptID", "expected_receipt_id", false),
	"source_line_id":       metadata.UUIDField("SourceLineID", "source_line_id", true),
	"item_binding_id":      metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"expected_quantity":    metadata.NumericField("ExpectedQuantity", "expected_quantity", false),
	"received_quantity":    metadata.NumericField("ReceivedQuantity", "received_quantity", false),
	"rejected_quantity":    metadata.NumericField("RejectedQuantity", "rejected_quantity", false),
	"uom_id":               metadata.UUIDField("UomID", "uom_id", false),
	"expected_lot_id":      metadata.UUIDField("ExpectedLotID", "expected_lot_id", true),
	"over_under_tolerance": metadata.NumericField("OverUnderTolerance", "over_under_tolerance", true),
	"status":               metadata.EnumField("Status", "status", []string{"open", "partial", "received", "closed", "cancelled"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", true),
})
