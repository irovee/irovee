package adjustmentrequestline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "adjustment_request_lines"

var ResourceDefinition = metadata.BaseResource("AdjustmentRequestLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"request_id":         metadata.UUIDField("RequestID", "request_id", false),
	"stock_identity_id":  metadata.UUIDField("StockIdentityID", "stock_identity_id", false),
	"item_binding_id":    metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"expected_quantity":  metadata.NumericField("ExpectedQuantity", "expected_quantity", false),
	"counted_quantity":   metadata.NumericField("CountedQuantity", "counted_quantity", false),
	"delta_quantity":     metadata.NumericField("DeltaQuantity", "delta_quantity", false),
	"uom_id":             metadata.UUIDField("UomID", "uom_id", false),
	"unit_cost_snapshot": metadata.NumericField("UnitCostSnapshot", "unit_cost_snapshot", true),
	"value_delta":        metadata.NumericField("ValueDelta", "value_delta", true),
	"note":               metadata.TextField("Note", "note"),
	"status":             metadata.EnumField("Status", "status", []string{"open", "validated", "posted", "rejected"}),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", true),
})
