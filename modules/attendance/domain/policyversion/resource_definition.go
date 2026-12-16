package policyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_versions"

var ResourceDefinition = metadata.BaseResource("PolicyVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"approval_workflow_key": metadata.NullableStringField("ApprovalWorkflowKey", "approval_workflow_key"),
	"calculation_rules":     metadata.JSONField("CalculationRules", "calculation_rules"),
	"effective_from":        metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_until":       metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"exception_rules":       metadata.JSONField("ExceptionRules", "exception_rules"),
	"leave_rules":           metadata.JSONField("LeaveRules", "leave_rules"),
	"lifecycle":             metadata.EnumField("Lifecycle", "lifecycle", []string{"draft", "testing", "pending_approval", "published", "superseded", "withdrawn"}),
	"overtime_rules":        metadata.JSONField("OvertimeRules", "overtime_rules"),
	"policy_set_id":         metadata.StringField("PolicySetID", "policy_set_id", ""),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"regional_snapshot":     metadata.JSONField("RegionalSnapshot", "regional_snapshot"),
	"version":               metadata.IntField("Version", "version", "1"),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"approved_at":           metadata.NullableTimeField("ApprovedAt", "approved_at"),
	"approved_by":           metadata.UUIDField("ApprovedBy", "approved_by", true),
	"ruleset_checksum":      metadata.StringField("RulesetChecksum", "ruleset_checksum", ""),
	"schema_version":        metadata.IntField("SchemaVersion", "schema_version", "1"),
	"validation_status":     metadata.EnumField("ValidationStatus", "validation_status", []string{"PENDING", "VALID", "INVALID"}),
})
