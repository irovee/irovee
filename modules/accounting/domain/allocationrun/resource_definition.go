package allocationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allocation_runs"

var ResourceDefinition = metadata.BaseResource("AllocationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"allocation_rule_id":    metadata.UUIDField("AllocationRuleID", "allocation_rule_id", false),
	"fiscal_period_id":      metadata.UUIDField("FiscalPeriodID", "fiscal_period_id", false),
	"input_digest":          metadata.StringField("InputDigest", "input_digest", ""),
	"journal_id":            metadata.UUIDField("JournalID", "journal_id", true),
	"status":                metadata.EnumField("Status", "status", []string{"pending", "approved", "posted", "failed", "reversed"}),
	"workflow_decision_ref": metadata.NullableStringField("WorkflowDecisionRef", "workflow_decision_ref"),
	"failure_code":          metadata.NullableStringField("FailureCode", "failure_code"),
	"completed_at":          metadata.NullableTimeField("CompletedAt", "completed_at"),
})
