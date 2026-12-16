package duplicatedecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "duplicate_decisions"

var ResourceDefinition = metadata.BaseResource("DuplicateDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"candidate_id":              metadata.UUIDField("CandidateID", "candidate_id", false),
	"decision":                  metadata.EnumField("Decision", "decision", []string{"distinct", "merge"}),
	"winner_customer_id":        metadata.UUIDField("WinnerCustomerID", "winner_customer_id", true),
	"reason_code":               metadata.TextField("ReasonCode", "reason_code"),
	"workflow_decision_ref":     metadata.TextField("WorkflowDecisionRef", "workflow_decision_ref"),
	"workflow_decision_version": metadata.TextField("WorkflowDecisionVersion", "workflow_decision_version"),
	"workflow_decision_digest":  metadata.StringField("WorkflowDecisionDigest", "workflow_decision_digest", ""),
	"human_reviewer_ref":        metadata.TextField("HumanReviewerRef", "human_reviewer_ref"),
	"decided_by":                metadata.TextField("DecidedBy", "decided_by"),
})
