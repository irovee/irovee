package egovtriagedecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_triage_decisions"

var ResourceDefinition = metadata.BaseResource("EgovTriageDecision", TableName, map[string]metadata.FieldDefinition{
	"case_id":             metadata.UUIDField("CaseID", "case_id", false),
	"decision_version":    metadata.IntField("DecisionVersion", "decision_version", ""),
	"safety_level":        metadata.EnumField("SafetyLevel", "safety_level", []string{"NONE", "SENSITIVE", "HIGH_RISK", "IMMINENT_HARM"}),
	"urgency":             metadata.EnumField("Urgency", "urgency", []string{"ROUTINE", "PRIORITY", "URGENT", "IMMEDIATE_SAFETY"}),
	"jurisdiction_status": metadata.EnumField("JurisdictionStatus", "jurisdiction_status", []string{"RESOLVED", "UNRESOLVED", "REFERRED", "OUT_OF_SCOPE"}),
	"jurisdiction_ref":    metadata.TextField("JurisdictionRef", "jurisdiction_ref"),
	"duplicate_status":    metadata.EnumField("DuplicateStatus", "duplicate_status", []string{"NOT_CHECKED", "NO_MATCH", "CANDIDATE", "LINKED", "MERGED", "REJECTED"}),
	"duplicate_case_id":   metadata.UUIDField("DuplicateCaseID", "duplicate_case_id", true),
	"reason_codes":        metadata.JSONField("ReasonCodes", "reason_codes"),
	"ai_run_ref":          metadata.TextField("AiRunRef", "ai_run_ref"),
	"reviewer_actor_ref":  metadata.TextField("ReviewerActorRef", "reviewer_actor_ref"),
	"decided_at":          metadata.TimeField("DecidedAt", "decided_at"),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":           metadata.LegacyTenantField(false),
})
