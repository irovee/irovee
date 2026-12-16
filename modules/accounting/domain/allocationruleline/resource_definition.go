package allocationruleline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allocation_rule_lines"

var ResourceDefinition = metadata.BaseResource("AllocationRuleLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"allocation_rule_id": metadata.UUIDField("AllocationRuleID", "allocation_rule_id", false),
	"line_number":        metadata.IntField("LineNumber", "line_number", ""),
	"target_account_id":  metadata.UUIDField("TargetAccountID", "target_account_id", false),
	"percentage":         metadata.NumericField("Percentage", "percentage", true),
	"dimension_values":   metadata.JSONField("DimensionValues", "dimension_values"),
})
