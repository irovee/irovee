package billingplanoutcomeevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "billing_plan_outcome_evidence"

var ResourceDefinition = metadata.BaseResource("BillingPlanOutcomeEvidence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"source_event_id":     metadata.UUIDField("SourceEventID", "source_event_id", false),
	"event_type":          metadata.StringField("EventType", "event_type", ""),
	"billing_plan_id":     metadata.UUIDField("BillingPlanID", "billing_plan_id", true),
	"source_contract_id":  metadata.UUIDField("SourceContractID", "source_contract_id", false),
	"installment_id":      metadata.UUIDField("InstallmentID", "installment_id", true),
	"source_milestone_id": metadata.UUIDField("SourceMilestoneID", "source_milestone_id", true),
	"outcome_status":      metadata.EnumField("OutcomeStatus", "outcome_status", []string{"materialized", "amended", "cancelled", "due", "cleared", "applied", "compensated", "reconciliation_required", "failed"}),
	"result_digest":       metadata.StringField("ResultDigest", "result_digest", ""),
	"occurred_at":         metadata.TimeField("OccurredAt", "occurred_at"),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
})
