package issueconfirmation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "issue_confirmations"

var ResourceDefinition = metadata.BaseResource("IssueConfirmation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"issue_line_id":     metadata.UUIDField("IssueLineID", "issue_line_id", false),
	"stock_identity_id": metadata.UUIDField("StockIdentityID", "stock_identity_id", false),
	"quantity":          metadata.NumericField("Quantity", "quantity", false),
	"uom_id":            metadata.UUIDField("UomID", "uom_id", false),
	"confirmed_at":      metadata.TimeField("ConfirmedAt", "confirmed_at"),
	"confirmed_by":      metadata.UUIDField("ConfirmedBy", "confirmed_by", false),
	"shipment_id":       metadata.UUIDField("ShipmentID", "shipment_id", true),
	"package_id":        metadata.UUIDField("PackageID", "package_id", true),
	"transaction_id":    metadata.UUIDField("TransactionID", "transaction_id", true),
})
