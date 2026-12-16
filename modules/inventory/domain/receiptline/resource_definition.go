package receiptline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "receipt_lines"

var ResourceDefinition = metadata.BaseResource("ReceiptLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"receipt_id":               metadata.UUIDField("ReceiptID", "receipt_id", false),
	"expected_receipt_line_id": metadata.UUIDField("ExpectedReceiptLineID", "expected_receipt_line_id", true),
	"item_binding_id":          metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"received_quantity":        metadata.NumericField("ReceivedQuantity", "received_quantity", false),
	"accepted_quantity":        metadata.NumericField("AcceptedQuantity", "accepted_quantity", false),
	"rejected_quantity":        metadata.NumericField("RejectedQuantity", "rejected_quantity", false),
	"uom_id":                   metadata.UUIDField("UomID", "uom_id", false),
	"lot_id":                   metadata.UUIDField("LotID", "lot_id", true),
	"serial_capture_required":  metadata.BoolField("SerialCaptureRequired", "serial_capture_required", "false"),
	"condition_id":             metadata.UUIDField("ConditionID", "condition_id", true),
	"ownership_type_id":        metadata.UUIDField("OwnershipTypeID", "ownership_type_id", true),
	"owner_party_id":           metadata.UUIDField("OwnerPartyID", "owner_party_id", true),
	"status":                   metadata.EnumField("Status", "status", []string{"open", "partially_accepted", "accepted", "dispositioned", "closed", "cancelled"}),
	"transaction_id":           metadata.UUIDField("TransactionID", "transaction_id", true),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", true),
})
