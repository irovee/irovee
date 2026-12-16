package egovdisclosurereview

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_disclosure_reviews"

var ResourceDefinition = metadata.BaseResource("EgovDisclosureReview", TableName, map[string]metadata.FieldDefinition{
	"case_id":                metadata.UUIDField("CaseID", "case_id", false),
	"derivative_id":          metadata.UUIDField("DerivativeID", "derivative_id", false),
	"review_version":         metadata.IntField("ReviewVersion", "review_version", ""),
	"review_kind":            metadata.EnumField("ReviewKind", "review_kind", []string{"LEGAL", "POLICY"}),
	"decision":               metadata.EnumField("Decision", "decision", []string{"APPROVED", "REJECTED", "CHANGES_REQUIRED"}),
	"reason_codes":           metadata.JSONField("ReasonCodes", "reason_codes"),
	"workflow_execution_ref": metadata.TextField("WorkflowExecutionRef", "workflow_execution_ref"),
	"reviewer_actor_ref":     metadata.TextField("ReviewerActorRef", "reviewer_actor_ref"),
	"decided_at":             metadata.TimeField("DecidedAt", "decided_at"),
	"row_version":            metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":             metadata.TextField("CreatedBy", "created_by"),
	"updated_by":             metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":              metadata.LegacyTenantField(false),
})
