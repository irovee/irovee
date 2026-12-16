package adjustmentrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "adjustment_requests"

var ResourceDefinition = metadata.BaseResource("AdjustmentRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"adjustment_number": metadata.StringField("AdjustmentNumber", "adjustment_number", ""),
	"node_id":           metadata.UUIDField("NodeID", "node_id", false),
	"adjustment_type":   metadata.StringField("AdjustmentType", "adjustment_type", ""),
	"reason_code":       metadata.StringField("ReasonCode", "reason_code", ""),
	"source_type":       metadata.NullableStringField("SourceType", "source_type"),
	"source_id":         metadata.UUIDField("SourceID", "source_id", true),
	"requested_at":      metadata.TimeField("RequestedAt", "requested_at"),
	"requested_by":      metadata.UUIDField("RequestedBy", "requested_by", true),
	"justification":     metadata.TextField("Justification", "justification"),
	"total_quantity":    metadata.NumericField("TotalQuantity", "total_quantity", false),
	"estimated_value":   metadata.NumericField("EstimatedValue", "estimated_value", true),
	"currency_code":     metadata.NullableStringField("CurrencyCode", "currency_code"),
	"workflow_ref":      metadata.UUIDField("WorkflowRef", "workflow_ref", true),
	"status":            metadata.EnumField("Status", "status", []string{"open", "approved", "posted", "rejected", "cancelled"}),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
})
