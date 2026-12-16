package task

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tasks"

var ResourceDefinition = metadata.BaseResource("Task", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"instance_id":      metadata.StringField("InstanceID", "instance_id", ""),
	"token_id":         metadata.StringField("TokenID", "token_id", ""),
	"node_id":          metadata.StringField("NodeID", "node_id", ""),
	"name":             metadata.StringField("Name", "name", ""),
	"status":           metadata.StringField("Status", "status", ""),
	"assignment_mode":  metadata.StringField("AssignmentMode", "assignment_mode", ""),
	"assignee_user_id": metadata.NullableStringField("AssigneeUserID", "assignee_user_id"),
	"claimed_by":       metadata.NullableStringField("ClaimedBy", "claimed_by"),
	"claimed_at":       metadata.NullableTimeField("ClaimedAt", "claimed_at"),
	"due_at":           metadata.NullableTimeField("DueAt", "due_at"),
	"escalation_at":    metadata.NullableTimeField("EscalationAt", "escalation_at"),
	"priority":         metadata.IntField("Priority", "priority", "50"),
	"approval_policy":  metadata.JSONField("ApprovalPolicy", "approval_policy"),
	"form_snapshot":    metadata.JSONField("FormSnapshot", "form_snapshot"),
	"output_data":      metadata.JSONField("OutputData", "output_data"),
	"revision":         metadata.BigIntField("Revision", "revision", false),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
})
