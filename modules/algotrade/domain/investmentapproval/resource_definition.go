package investmentapproval

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "investment_approvals"

var ResourceDefinition = metadata.BaseResource("InvestmentApproval", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"actor_user_id":          metadata.StringField("ActorUserID", "actor_user_id", ""),
	"data":                   metadata.JSONField("Data", "data"),
	"decided_at":             metadata.TimeField("DecidedAt", "decided_at"),
	"decision":               metadata.EnumField("Decision", "decision", []string{"approved", "rejected", "changes_requested", "revoked"}),
	"disclosures_accepted":   metadata.BoolField("DisclosuresAccepted", "disclosures_accepted", "false"),
	"investment_proposal_id": metadata.StringField("InvestmentProposalID", "investment_proposal_id", ""),
	"proposal_hash":          metadata.StringField("ProposalHash", "proposal_hash", ""),
	"reason":                 metadata.TextField("Reason", "reason"),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
