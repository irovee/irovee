package investmentproposal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "investment_proposals"

var ResourceDefinition = metadata.BaseResource("InvestmentProposal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"ai_audit_ref":        metadata.NullableStringField("AiAuditRef", "ai_audit_ref"),
	"ai_model":            metadata.NullableStringField("AiModel", "ai_model"),
	"ai_provider":         metadata.NullableStringField("AiProvider", "ai_provider"),
	"data":                metadata.JSONField("Data", "data"),
	"explanation":         metadata.TextField("Explanation", "explanation"),
	"investment_goal_id":  metadata.StringField("InvestmentGoalID", "investment_goal_id", ""),
	"investor_profile_id": metadata.StringField("InvestorProfileID", "investor_profile_id", ""),
	"portfolio_id":        metadata.NullableStringField("PortfolioID", "portfolio_id"),
	"proposal_hash":       metadata.StringField("ProposalHash", "proposal_hash", ""),
	"proposal_version":    metadata.IntField("ProposalVersion", "proposal_version", "1"),
	"risk_assessment_id":  metadata.StringField("RiskAssessmentID", "risk_assessment_id", ""),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "review_required", "simulated", "approved", "rejected", "expired", "superseded"}),
	"valid_until":         metadata.NullableTimeField("ValidUntil", "valid_until"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"review_notes":        metadata.TextField("ReviewNotes", "review_notes"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
