package assignmentrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assignment_rules"

var ResourceDefinition = metadata.BaseResource("AssignmentRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"assignee_ids":     metadata.JSONField("AssigneeIds", "assignee_ids"),
	"code":             metadata.StringField("Code", "code", ""),
	"condition_json":   metadata.JSONField("ConditionJson", "condition_json"),
	"name":             metadata.StringField("Name", "name", ""),
	"priority":         metadata.IntField("Priority", "priority", "100"),
	"revision":         metadata.BigIntField("Revision", "revision", false),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"strategy":         metadata.EnumField("Strategy", "strategy", []string{"fixed", "round_robin", "least_loaded"}),
	"subject_resource": metadata.EnumField("SubjectResource", "subject_resource", []string{"account", "contact", "lead", "opportunity"}),
	"trigger":          metadata.EnumField("Trigger", "trigger", []string{"create", "update", "manual"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":  metadata.UUIDField("OrganizationID", "organization_id", false),
})
