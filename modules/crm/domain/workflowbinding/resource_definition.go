package workflowbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "workflow_bindings"

var ResourceDefinition = metadata.BaseResource("WorkflowBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"action":           metadata.StringField("Action", "action", ""),
	"code":             metadata.StringField("Code", "code", ""),
	"condition_json":   metadata.JSONField("ConditionJson", "condition_json"),
	"name":             metadata.StringField("Name", "name", ""),
	"priority":         metadata.IntField("Priority", "priority", "100"),
	"revision":         metadata.BigIntField("Revision", "revision", false),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"subject_resource": metadata.EnumField("SubjectResource", "subject_resource", []string{"account", "contact", "lead", "opportunity", "privacy_request"}),
	"workflow_key":     metadata.StringField("WorkflowKey", "workflow_key", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":  metadata.UUIDField("OrganizationID", "organization_id", false),
})
