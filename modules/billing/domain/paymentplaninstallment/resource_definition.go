package paymentplaninstallment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_plan_installments"

var ResourceDefinition = metadata.BaseResource("PaymentPlanInstallment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"allocated_amount":    metadata.NumericField("AllocatedAmount", "allocated_amount", false),
	"due_amount":          metadata.NumericField("DueAmount", "due_amount", false),
	"due_at":              metadata.NullableTimeField("DueAt", "due_at"),
	"invoice_id":          metadata.UUIDField("InvoiceID", "invoice_id", true),
	"outstanding_amount":  metadata.NumericField("OutstandingAmount", "outstanding_amount", false),
	"payment_plan_id":     metadata.UUIDField("PaymentPlanID", "payment_plan_id", false),
	"plan_version_id":     metadata.UUIDField("PlanVersionID", "plan_version_id", false),
	"sequence_no":         metadata.IntField("SequenceNo", "sequence_no", ""),
	"source_milestone_id": metadata.UUIDField("SourceMilestoneID", "source_milestone_id", false),
	"status":              metadata.EnumField("Status", "status", []string{"pending_trigger", "due", "partially_paid", "paid", "overdue", "waived", "cancelled"}),
	"trigger_type":        metadata.StringField("TriggerType", "trigger_type", ""),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
