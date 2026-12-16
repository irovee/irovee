package proposalallocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "proposal_allocations"

var ResourceDefinition = metadata.BaseResource("ProposalAllocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"action":                 metadata.EnumField("Action", "action", []string{"buy", "hold", "reduce", "sell"}),
	"asset_class":            metadata.EnumField("AssetClass", "asset_class", []string{"equity", "etf", "cash"}),
	"current_weight":         metadata.NumericField("CurrentWeight", "current_weight", false),
	"data":                   metadata.JSONField("Data", "data"),
	"instrument_id":          metadata.StringField("InstrumentID", "instrument_id", ""),
	"investment_proposal_id": metadata.StringField("InvestmentProposalID", "investment_proposal_id", ""),
	"rationale":              metadata.TextField("Rationale", "rationale"),
	"target_value":           metadata.NumericField("TargetValue", "target_value", false),
	"target_weight":          metadata.NumericField("TargetWeight", "target_weight", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"review_notes":           metadata.TextField("ReviewNotes", "review_notes"),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
