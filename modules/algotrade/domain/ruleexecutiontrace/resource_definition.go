package ruleexecutiontrace

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "rule_execution_traces"

var ResourceDefinition = metadata.BaseResource("RuleExecutionTrace", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"data":                      metadata.JSONField("Data", "data"),
	"status":                    metadata.EnumField("Status", "status", []string{"passed", "failed", "timeout", "blocked"}),
	"created_by":                metadata.TextField("CreatedBy", "created_by"),
	"updated_by":                metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"completed_at":              metadata.NullableTimeField("CompletedAt", "completed_at"),
	"cpu_ms":                    metadata.IntField("CpuMs", "cpu_ms", "0"),
	"rule_id":                   metadata.StringField("RuleID", "rule_id", ""),
	"rule_version_id":           metadata.StringField("RuleVersionID", "rule_version_id", ""),
	"decision":                  metadata.EnumField("Decision", "decision", []string{"no_action", "emit_intent", "block", "error"}),
	"error_code":                metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":             metadata.NullableStringField("ErrorMessage", "error_message"),
	"input":                     metadata.JSONField("Input", "input"),
	"memory_mb":                 metadata.IntField("MemoryMb", "memory_mb", "0"),
	"mode":                      metadata.EnumField("Mode", "mode", []string{"validate", "test", "paper", "live"}),
	"network_attempted":         metadata.BoolField("NetworkAttempted", "network_attempted", "false"),
	"order_placement_attempted": metadata.BoolField("OrderPlacementAttempted", "order_placement_attempted", "false"),
	"output":                    metadata.JSONField("Output", "output"),
	"started_at":                metadata.TimeField("StartedAt", "started_at"),
	"strategy_id":               metadata.NullableStringField("StrategyID", "strategy_id"),
	"strategy_run_id":           metadata.NullableStringField("StrategyRunID", "strategy_run_id"),
	"trace":                     metadata.JSONField("Trace", "trace"),
})
