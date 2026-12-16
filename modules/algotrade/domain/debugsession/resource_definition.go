package debugsession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "debug_sessions"

var ResourceDefinition = metadata.BaseResource("DebugSession", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"data":                metadata.JSONField("Data", "data"),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "active", "completed", "expired", "canceled"}),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"ended_at":            metadata.NullableTimeField("EndedAt", "ended_at"),
	"expires_at":          metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"mode":                metadata.EnumField("Mode", "mode", []string{"dry_cycle", "condition_trace", "price_override"}),
	"started_at":          metadata.NullableTimeField("StartedAt", "started_at"),
	"strategy_id":         metadata.StringField("StrategyID", "strategy_id", ""),
	"strategy_run_id":     metadata.NullableStringField("StrategyRunID", "strategy_run_id"),
	"strategy_version_id": metadata.StringField("StrategyVersionID", "strategy_version_id", ""),
})
