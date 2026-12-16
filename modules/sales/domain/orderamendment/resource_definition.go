package orderamendment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_amendments"

var ResourceDefinition = metadata.BaseResource("OrderAmendment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"order_id":          metadata.UUIDField("OrderID", "order_id", false),
	"base_version":      metadata.BigIntField("BaseVersion", "base_version", false),
	"target_version":    metadata.BigIntField("TargetVersion", "target_version", false),
	"reason_code":       metadata.StringField("ReasonCode", "reason_code", ""),
	"requested_changes": metadata.JSONField("RequestedChanges", "requested_changes"),
	"status":            metadata.EnumField("Status", "status", []string{"pending", "approved", "rejected", "applied", "cancelled"}),
	"workflow_ref":      metadata.NullableStringField("WorkflowRef", "workflow_ref"),
})
