package slaclock

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sla_clocks"

var ResourceDefinition = metadata.BaseResource("SlaClock", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"case_id":        metadata.UUIDField("CaseID", "case_id", false),
	"sla_policy_id":  metadata.UUIDField("SlaPolicyID", "sla_policy_id", false),
	"objective":      metadata.StringField("Objective", "objective", ""),
	"started_at":     metadata.TimeField("StartedAt", "started_at"),
	"due_at":         metadata.TimeField("DueAt", "due_at"),
	"status":         metadata.StringField("Status", "status", ""),
	"paused_seconds": metadata.BigIntField("PausedSeconds", "paused_seconds", false),
	"version":        metadata.BigIntField("Version", "version", false),
})
