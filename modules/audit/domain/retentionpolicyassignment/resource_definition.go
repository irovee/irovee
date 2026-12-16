package retentionpolicyassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_policy_assignments"

var ResourceDefinition = metadata.BaseResource("RetentionPolicyAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"policy_version_id":      metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"module_key":             metadata.TextField("ModuleKey", "module_key"),
	"retention_class":        metadata.TextField("RetentionClass", "retention_class"),
	"table_name":             metadata.TextField("TableName", "table_name"),
	"priority":               metadata.IntField("Priority", "priority", "0"),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":                 metadata.EnumField("Status", "status", []string{"active", "retired"}),
	"created_by":             metadata.TextField("CreatedBy", "created_by"),
	"assignment_version":     metadata.BigIntField("AssignmentVersion", "assignment_version", false),
	"source_setting_version": metadata.BigIntField("SourceSettingVersion", "source_setting_version", false),
	"approval_ref":           metadata.TextField("ApprovalRef", "approval_ref"),
})
