package egovverificationassessment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_verification_assessments"

var ResourceDefinition = metadata.BaseResource("EgovVerificationAssessment", TableName, map[string]metadata.FieldDefinition{
	"case_id":               metadata.UUIDField("CaseID", "case_id", false),
	"assessment_version":    metadata.IntField("AssessmentVersion", "assessment_version", ""),
	"evidence_confidence":   metadata.EnumField("EvidenceConfidence", "evidence_confidence", []string{"UNASSESSED", "LOW", "MEDIUM", "HIGH", "INCONCLUSIVE"}),
	"claim_confidence":      metadata.EnumField("ClaimConfidence", "claim_confidence", []string{"UNASSESSED", "LOW", "MEDIUM", "HIGH", "INCONCLUSIVE"}),
	"evidence_reason_codes": metadata.JSONField("EvidenceReasonCodes", "evidence_reason_codes"),
	"claim_reason_codes":    metadata.JSONField("ClaimReasonCodes", "claim_reason_codes"),
	"evidence_set_digest":   metadata.StringField("EvidenceSetDigest", "evidence_set_digest", ""),
	"ai_run_ref":            metadata.TextField("AiRunRef", "ai_run_ref"),
	"reviewer_actor_ref":    metadata.TextField("ReviewerActorRef", "reviewer_actor_ref"),
	"assessed_at":           metadata.TimeField("AssessedAt", "assessed_at"),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":            metadata.TextField("CreatedBy", "created_by"),
	"updated_by":            metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":             metadata.LegacyTenantField(false),
})
