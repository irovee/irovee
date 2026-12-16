package allocationdemand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allocation_demands"

var ResourceDefinition = metadata.BaseResource("AllocationDemand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"order_id":             metadata.UUIDField("OrderID", "order_id", false),
	"order_version":        metadata.BigIntField("OrderVersion", "order_version", false),
	"reservation_group_id": metadata.UUIDField("ReservationGroupID", "reservation_group_id", false),
	"line_quantities":      metadata.JSONField("LineQuantities", "line_quantities"),
	"status":               metadata.EnumField("Status", "status", []string{"pending", "accepted", "partial", "rejected", "cancelled"}),
	"decision_ref":         metadata.NullableStringField("DecisionRef", "decision_ref"),
})
