package expectedreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "expected_receipts"

var ResourceDefinition = metadata.BaseResource("ExpectedReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"receipt_number":    metadata.StringField("ReceiptNumber", "receipt_number", ""),
	"node_id":           metadata.UUIDField("NodeID", "node_id", false),
	"source_module":     metadata.NullableStringField("SourceModule", "source_module"),
	"source_type":       metadata.NullableStringField("SourceType", "source_type"),
	"source_id":         metadata.UUIDField("SourceID", "source_id", true),
	"supplier_party_id": metadata.UUIDField("SupplierPartyID", "supplier_party_id", true),
	"expected_from":     metadata.NullableTimeField("ExpectedFrom", "expected_from"),
	"expected_to":       metadata.NullableTimeField("ExpectedTo", "expected_to"),
	"receipt_type":      metadata.NullableStringField("ReceiptType", "receipt_type"),
	"status":            metadata.EnumField("Status", "status", []string{"planned", "open", "closed", "cancelled"}),
	"closed_at":         metadata.NullableTimeField("ClosedAt", "closed_at"),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", true),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
})
