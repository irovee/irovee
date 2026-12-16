package paymentplanadjustment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_plan_adjustments"

var ResourceDefinition = metadata.BaseResource("PaymentPlanAdjustment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"adjustment_type":       metadata.EnumField("AdjustmentType", "adjustment_type", []string{"reschedule", "prepayment", "waiver", "tax_change", "delay_charge", "cancellation", "transfer", "refund", "correction"}),
	"amount":                metadata.NumericField("Amount", "amount", false),
	"occurred_at":           metadata.TimeField("OccurredAt", "occurred_at"),
	"payment_plan_id":       metadata.UUIDField("PaymentPlanID", "payment_plan_id", false),
	"plan_version_id":       metadata.UUIDField("PlanVersionID", "plan_version_id", false),
	"reason_code":           metadata.StringField("ReasonCode", "reason_code", ""),
	"source_event_id":       metadata.UUIDField("SourceEventID", "source_event_id", false),
	"workflow_decision_ref": metadata.NullableStringField("WorkflowDecisionRef", "workflow_decision_ref"),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
