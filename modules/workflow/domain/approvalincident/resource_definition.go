package approvalincident

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "approval_incidents"

var ResourceDefinition = metadata.BaseResource("ApprovalIncident", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"instance_id":       metadata.StringField("InstanceID", "instance_id", ""),
	"round_id":          metadata.NullableStringField("RoundID", "round_id"),
	"task_id":           metadata.NullableStringField("TaskID", "task_id"),
	"incident_type":     metadata.StringField("IncidentType", "incident_type", ""),
	"status":            metadata.EnumField("Status", "status", []string{"open", "retrying", "resolved", "cancelled"}),
	"error_code":        metadata.StringField("ErrorCode", "error_code", ""),
	"message":           metadata.TextField("Message", "message"),
	"retryable":         metadata.BoolField("Retryable", "retryable", "false"),
	"assigned_role_key": metadata.NullableStringField("AssignedRoleKey", "assigned_role_key"),
	"resolution_action": metadata.NullableStringField("ResolutionAction", "resolution_action"),
	"resolution_reason": metadata.TextField("ResolutionReason", "resolution_reason"),
	"resolved_by":       metadata.NullableStringField("ResolvedBy", "resolved_by"),
	"opened_at":         metadata.TimeField("OpenedAt", "opened_at"),
	"resolved_at":       metadata.NullableTimeField("ResolvedAt", "resolved_at"),
})
