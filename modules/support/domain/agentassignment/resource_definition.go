package agentassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "agent_assignments"

var ResourceDefinition = metadata.BaseResource("AgentAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"case_id":     metadata.UUIDField("CaseID", "case_id", false),
	"queue_id":    metadata.UUIDField("QueueID", "queue_id", false),
	"agent_ref":   metadata.NullableStringField("AgentRef", "agent_ref"),
	"assigned_at": metadata.TimeField("AssignedAt", "assigned_at"),
	"ended_at":    metadata.NullableTimeField("EndedAt", "ended_at"),
	"reason_code": metadata.StringField("ReasonCode", "reason_code", ""),
	"version":     metadata.BigIntField("Version", "version", false),
})
