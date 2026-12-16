package supplierlifecycleaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_lifecycle_actions"

var ResourceDefinition = metadata.BaseResource("SupplierLifecycleAction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"status":          metadata.StringField("Status", "status", ""),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":  metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":  metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":     metadata.UUIDField("SupplierID", "supplier_id", false),
	"action_type":     metadata.StringField("ActionType", "action_type", ""),
	"reason_code":     metadata.StringField("ReasonCode", "reason_code", ""),
	"reason_text":     metadata.TextField("ReasonText", "reason_text"),
	"workflow_ref":    metadata.StringField("WorkflowRef", "workflow_ref", ""),
	"impact_snapshot": metadata.JSONField("ImpactSnapshot", "impact_snapshot"),
	"decision":        metadata.NullableStringField("Decision", "decision"),
	"decision_ref":    metadata.NullableStringField("DecisionRef", "decision_ref"),
	"effective_at":    metadata.NullableTimeField("EffectiveAt", "effective_at"),
})
