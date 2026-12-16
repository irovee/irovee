package approvalvote

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "approval_votes"

var ResourceDefinition = metadata.BaseResource("ApprovalVote", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"round_id":                  metadata.StringField("RoundID", "round_id", ""),
	"eligibility_id":            metadata.StringField("EligibilityID", "eligibility_id", ""),
	"actor_principal_id":        metadata.StringField("ActorPrincipalID", "actor_principal_id", ""),
	"on_behalf_of_principal_id": metadata.NullableStringField("OnBehalfOfPrincipalID", "on_behalf_of_principal_id"),
	"outcome":                   metadata.EnumField("Outcome", "outcome", []string{"approve", "reject", "abstain", "request_changes"}),
	"weight":                    metadata.NumericField("Weight", "weight", false),
	"comment":                   metadata.TextField("Comment", "comment"),
	"evidence_refs":             metadata.JSONField("EvidenceRefs", "evidence_refs"),
	"form_data":                 metadata.JSONField("FormData", "form_data"),
	"idempotency_key":           metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"supersedes_vote_id":        metadata.NullableStringField("SupersedesVoteID", "supersedes_vote_id"),
	"is_current":                metadata.BoolField("IsCurrent", "is_current", "true"),
})
