package layoutassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "layout_assignments"

var ResourceDefinition = metadata.BaseResource("LayoutAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"scope_type":             metadata.EnumField("ScopeType", "scope_type", []string{"TENANT", "APP", "ROLE", "USER"}),
	"scope_ref":              metadata.StringField("ScopeRef", "scope_ref", ""),
	"application_ref":        metadata.StringField("ApplicationRef", "application_ref", ""),
	"navigation_version_id":  metadata.UUIDField("NavigationVersionID", "navigation_version_id", true),
	"page_layout_version_id": metadata.UUIDField("PageLayoutVersionID", "page_layout_version_id", true),
	"priority":               metadata.IntField("Priority", "priority", "0"),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"workflow_instance_ref":  metadata.NullableStringField("WorkflowInstanceRef", "workflow_instance_ref"),
	"status":                 metadata.StringField("Status", "status", ""),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":            metadata.BigIntField("RowVersion", "row_version", false),
})
