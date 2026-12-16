package customerimportreview

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_import_reviews"

var ResourceDefinition = metadata.BaseResource("CustomerImportReview", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"document_ref":              metadata.TextField("DocumentRef", "document_ref"),
	"document_version":          metadata.TextField("DocumentVersion", "document_version"),
	"document_digest":           metadata.StringField("DocumentDigest", "document_digest", ""),
	"ai_proposal_ref":           metadata.TextField("AiProposalRef", "ai_proposal_ref"),
	"ai_proposal_version":       metadata.TextField("AiProposalVersion", "ai_proposal_version"),
	"ai_proposal_digest":        metadata.StringField("AiProposalDigest", "ai_proposal_digest", ""),
	"workflow_decision_ref":     metadata.TextField("WorkflowDecisionRef", "workflow_decision_ref"),
	"workflow_decision_version": metadata.TextField("WorkflowDecisionVersion", "workflow_decision_version"),
	"workflow_decision_digest":  metadata.StringField("WorkflowDecisionDigest", "workflow_decision_digest", ""),
	"model_version":             metadata.TextField("ModelVersion", "model_version"),
	"prompt_version":            metadata.TextField("PromptVersion", "prompt_version"),
	"safety_policy_version":     metadata.TextField("SafetyPolicyVersion", "safety_policy_version"),
	"human_reviewer_ref":        metadata.TextField("HumanReviewerRef", "human_reviewer_ref"),
	"accepted_by":               metadata.TextField("AcceptedBy", "accepted_by"),
	"accepted_at":               metadata.TimeField("AcceptedAt", "accepted_at"),
	"customer_count":            metadata.IntField("CustomerCount", "customer_count", ""),
	"pending_duplicate_count":   metadata.IntField("PendingDuplicateCount", "pending_duplicate_count", ""),
})
