package egovremediationproof

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_remediation_proofs"

var ResourceDefinition = metadata.BaseResource("EgovRemediationProof", TableName, map[string]metadata.FieldDefinition{
	"case_id":                 metadata.UUIDField("CaseID", "case_id", false),
	"agency_response_id":      metadata.UUIDField("AgencyResponseID", "agency_response_id", true),
	"proof_version":           metadata.IntField("ProofVersion", "proof_version", ""),
	"proof_document_ref":      metadata.TextField("ProofDocumentRef", "proof_document_ref"),
	"agency_claim_snapshot":   metadata.JSONField("AgencyClaimSnapshot", "agency_claim_snapshot"),
	"verification_decision":   metadata.EnumField("VerificationDecision", "verification_decision", []string{"PENDING", "ADEQUATE", "INADEQUATE", "INCONCLUSIVE"}),
	"reviewer_actor_ref":      metadata.TextField("ReviewerActorRef", "reviewer_actor_ref"),
	"complainant_disposition": metadata.EnumField("ComplainantDisposition", "complainant_disposition", []string{"NOT_REQUESTED", "ACCEPTED", "DISPUTED", "NO_RESPONSE"}),
	"verified_at":             metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"disputed_at":             metadata.NullableTimeField("DisputedAt", "disputed_at"),
	"reopened_case_id":        metadata.UUIDField("ReopenedCaseID", "reopened_case_id", true),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":              metadata.TextField("CreatedBy", "created_by"),
	"updated_by":              metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":               metadata.LegacyTenantField(false),
})
