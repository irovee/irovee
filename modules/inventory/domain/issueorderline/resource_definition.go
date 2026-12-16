package issueorderline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "issue_order_lines"

var ResourceDefinition = metadata.BaseResource("IssueOrderLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"issue_order_id":        metadata.UUIDField("IssueOrderID", "issue_order_id", false),
	"source_line_id":        metadata.UUIDField("SourceLineID", "source_line_id", true),
	"item_binding_id":       metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"requested_quantity":    metadata.NumericField("RequestedQuantity", "requested_quantity", false),
	"allocated_quantity":    metadata.NumericField("AllocatedQuantity", "allocated_quantity", false),
	"issued_quantity":       metadata.NumericField("IssuedQuantity", "issued_quantity", false),
	"uom_id":                metadata.UUIDField("UomID", "uom_id", false),
	"reservation_demand_id": metadata.UUIDField("ReservationDemandID", "reservation_demand_id", true),
	"lot_policy":            metadata.TextField("LotPolicy", "lot_policy"),
	"substitution_policy":   metadata.TextField("SubstitutionPolicy", "substitution_policy"),
	"status":                metadata.EnumField("Status", "status", []string{"open", "allocated", "issued", "closed", "cancelled"}),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", true),
})
