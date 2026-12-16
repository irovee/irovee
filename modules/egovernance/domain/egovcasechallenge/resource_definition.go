package egovcasechallenge

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_case_challenges"

var ResourceDefinition = metadata.BaseResource("EgovCaseChallenge", TableName, map[string]metadata.FieldDefinition{
	"case_id":                 metadata.UUIDField("CaseID", "case_id", false),
	"package_id":              metadata.UUIDField("PackageID", "package_id", true),
	"challenge_type":          metadata.EnumField("ChallengeType", "challenge_type", []string{"CORRECTION", "TAKEDOWN", "APPEAL"}),
	"challenger_actor_ref":    metadata.TextField("ChallengerActorRef", "challenger_actor_ref"),
	"grounds_codes":           metadata.JSONField("GroundsCodes", "grounds_codes"),
	"supporting_document_ref": metadata.TextField("SupportingDocumentRef", "supporting_document_ref"),
	"workflow_execution_ref":  metadata.TextField("WorkflowExecutionRef", "workflow_execution_ref"),
	"decision":                metadata.EnumField("Decision", "decision", []string{"PENDING", "UPHELD", "PARTIALLY_UPHELD", "REJECTED", "WITHDRAWN"}),
	"decision_reason_codes":   metadata.JSONField("DecisionReasonCodes", "decision_reason_codes"),
	"filed_at":                metadata.TimeField("FiledAt", "filed_at"),
	"decided_at":              metadata.NullableTimeField("DecidedAt", "decided_at"),
	"supersedes_challenge_id": metadata.UUIDField("SupersedesChallengeID", "supersedes_challenge_id", true),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":              metadata.TextField("CreatedBy", "created_by"),
	"updated_by":              metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":               metadata.LegacyTenantField(false),
})
