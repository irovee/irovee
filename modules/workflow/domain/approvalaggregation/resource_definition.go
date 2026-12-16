package approvalaggregation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "approval_aggregations"

var ResourceDefinition = metadata.BaseResource("ApprovalAggregation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"round_id":       metadata.StringField("RoundID", "round_id", ""),
	"sequence":       metadata.IntField("Sequence", "sequence", ""),
	"eligible_count": metadata.IntField("EligibleCount", "eligible_count", ""),
	"approve_count":  metadata.IntField("ApproveCount", "approve_count", ""),
	"reject_count":   metadata.IntField("RejectCount", "reject_count", ""),
	"abstain_count":  metadata.IntField("AbstainCount", "abstain_count", ""),
	"approve_weight": metadata.NumericField("ApproveWeight", "approve_weight", false),
	"reject_weight":  metadata.NumericField("RejectWeight", "reject_weight", false),
	"result":         metadata.EnumField("Result", "result", []string{"pending", "approved", "rejected", "changes_requested"}),
	"input_hash":     metadata.StringField("InputHash", "input_hash", ""),
	"calculated_at":  metadata.TimeField("CalculatedAt", "calculated_at"),
})
