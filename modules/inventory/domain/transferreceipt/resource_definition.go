package transferreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transfer_receipts"

var ResourceDefinition = metadata.BaseResource("TransferReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"transfer_id":          metadata.UUIDField("TransferID", "transfer_id", false),
	"transfer_shipment_id": metadata.UUIDField("TransferShipmentID", "transfer_shipment_id", false),
	"receipt_id":           metadata.UUIDField("ReceiptID", "receipt_id", true),
	"received_at":          metadata.NullableTimeField("ReceivedAt", "received_at"),
	"status":               metadata.EnumField("Status", "status", []string{"open", "partial", "completed", "disputed", "closed"}),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", true),
})
