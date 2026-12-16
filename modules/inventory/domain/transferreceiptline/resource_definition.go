package transferreceiptline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transfer_receipt_lines"

var ResourceDefinition = metadata.BaseResource("TransferReceiptLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"transfer_receipt_id":    metadata.UUIDField("TransferReceiptID", "transfer_receipt_id", false),
	"transfer_line_id":       metadata.UUIDField("TransferLineID", "transfer_line_id", false),
	"shipped_quantity":       metadata.NumericField("ShippedQuantity", "shipped_quantity", false),
	"received_quantity":      metadata.NumericField("ReceivedQuantity", "received_quantity", false),
	"damaged_quantity":       metadata.NumericField("DamagedQuantity", "damaged_quantity", false),
	"missing_quantity":       metadata.NumericField("MissingQuantity", "missing_quantity", false),
	"receipt_transaction_id": metadata.UUIDField("ReceiptTransactionID", "receipt_transaction_id", true),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", true),
})
