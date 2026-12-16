package receipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "receipts"

var ResourceDefinition = metadata.BaseResource("Receipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"receipt_number":       metadata.StringField("ReceiptNumber", "receipt_number", ""),
	"node_id":              metadata.UUIDField("NodeID", "node_id", false),
	"expected_receipt_id":  metadata.UUIDField("ExpectedReceiptID", "expected_receipt_id", true),
	"receipt_type":         metadata.NullableStringField("ReceiptType", "receipt_type"),
	"source_module":        metadata.NullableStringField("SourceModule", "source_module"),
	"source_type":          metadata.NullableStringField("SourceType", "source_type"),
	"source_id":            metadata.UUIDField("SourceID", "source_id", true),
	"arrived_at":           metadata.NullableTimeField("ArrivedAt", "arrived_at"),
	"receiving_started_at": metadata.NullableTimeField("ReceivingStartedAt", "receiving_started_at"),
	"completed_at":         metadata.NullableTimeField("CompletedAt", "completed_at"),
	"received_by":          metadata.UUIDField("ReceivedBy", "received_by", true),
	"status":               metadata.EnumField("Status", "status", []string{"open", "in_progress", "completed", "closed", "cancelled"}),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", true),
})
