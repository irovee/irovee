package paymentplanclearancedecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_plan_clearance_decisions"

var ResourceDefinition = metadata.BaseResource("PaymentPlanClearanceDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"balance_digest":     metadata.StringField("BalanceDigest", "balance_digest", ""),
	"clearance_type":     metadata.StringField("ClearanceType", "clearance_type", ""),
	"decided_at":         metadata.TimeField("DecidedAt", "decided_at"),
	"decision":           metadata.EnumField("Decision", "decision", []string{"approved", "blocked"}),
	"outstanding_amount": metadata.NumericField("OutstandingAmount", "outstanding_amount", false),
	"overdue_amount":     metadata.NumericField("OverdueAmount", "overdue_amount", false),
	"payment_plan_id":    metadata.UUIDField("PaymentPlanID", "payment_plan_id", false),
	"reason_code":        metadata.StringField("ReasonCode", "reason_code", ""),
	"request_event_id":   metadata.UUIDField("RequestEventID", "request_event_id", false),
	"unresolved_amount":  metadata.NumericField("UnresolvedAmount", "unresolved_amount", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
