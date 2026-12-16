package automationrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "automation_rules"

var ResourceDefinition = metadata.BaseResource("AutomationRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"actions_json":     metadata.JSONField("ActionsJson", "actions_json"),
	"code":             metadata.StringField("Code", "code", ""),
	"condition_json":   metadata.JSONField("ConditionJson", "condition_json"),
	"max_depth":        metadata.IntField("MaxDepth", "max_depth", "3"),
	"name":             metadata.StringField("Name", "name", ""),
	"priority":         metadata.IntField("Priority", "priority", "100"),
	"revision":         metadata.BigIntField("Revision", "revision", false),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"subject_resource": metadata.EnumField("SubjectResource", "subject_resource", []string{"account", "contact", "lead", "opportunity", "activity", "task"}),
	"trigger":          metadata.EnumField("Trigger", "trigger", []string{"create", "update", "stage_change", "scheduled"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":  metadata.UUIDField("OrganizationID", "organization_id", false),
})
