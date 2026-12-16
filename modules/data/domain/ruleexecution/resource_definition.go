package ruleexecution

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "rule_executions"

var ResourceDefinition = metadata.BaseResource("RuleExecution", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"app_id":          metadata.StringField("AppID", "app_id", ""),
	"automation_key":  metadata.StringField("AutomationKey", "automation_key", ""),
	"record_id":       metadata.NullableStringField("RecordID", "record_id"),
	"matched":         metadata.BoolField("Matched", "matched", ""),
	"mutation_count":  metadata.IntField("MutationCount", "mutation_count", "0"),
	"outcome":         metadata.StringField("Outcome", "outcome", ""),
	"error_code":      metadata.NullableStringField("ErrorCode", "error_code"),
	"duration_ms":     metadata.IntField("DurationMs", "duration_ms", "0"),
	"environment_key": metadata.StringField("EnvironmentKey", "environment_key", ""),
})
