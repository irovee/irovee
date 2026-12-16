package proposalsimulation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "proposal_simulations"

var ResourceDefinition = metadata.BaseResource("ProposalSimulation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"completed_at":           metadata.NullableTimeField("CompletedAt", "completed_at"),
	"data":                   metadata.JSONField("Data", "data"),
	"investment_proposal_id": metadata.StringField("InvestmentProposalID", "investment_proposal_id", ""),
	"metrics":                metadata.JSONField("Metrics", "metrics"),
	"period_end":             metadata.TimeField("PeriodEnd", "period_end"),
	"period_start":           metadata.TimeField("PeriodStart", "period_start"),
	"reproducibility_hash":   metadata.StringField("ReproducibilityHash", "reproducibility_hash", ""),
	"status":                 metadata.EnumField("Status", "status", []string{"pending", "running", "completed", "failed", "cancelled"}),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"label":                  metadata.NullableStringField("Label", "label"),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
