package approvalround

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "approval_rounds"

var ResourceDefinition = metadata.BaseResource("ApprovalRound", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"instance_id":           metadata.StringField("InstanceID", "instance_id", ""),
	"task_id":               metadata.NullableStringField("TaskID", "task_id"),
	"policy_version_id":     metadata.StringField("PolicyVersionID", "policy_version_id", ""),
	"round_key":             metadata.StringField("RoundKey", "round_key", ""),
	"round_number":          metadata.IntField("RoundNumber", "round_number", ""),
	"status":                metadata.EnumField("Status", "status", []string{"opening", "open", "assignment_blocked", "decided", "stale", "cancelled"}),
	"subject_version":       metadata.StringField("SubjectVersion", "subject_version", ""),
	"approval_input_digest": metadata.StringField("ApprovalInputDigest", "approval_input_digest", ""),
	"opened_at":             metadata.TimeField("OpenedAt", "opened_at"),
	"decided_at":            metadata.NullableTimeField("DecidedAt", "decided_at"),
})
