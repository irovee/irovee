package assignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assignments"

var ResourceDefinition = metadata.BaseResource("Assignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"project_id":         metadata.NullableStringField("ProjectID", "project_id"),
	"assignment_type":    metadata.StringField("AssignmentType", "assignment_type", ""),
	"target_locale_id":   metadata.NullableStringField("TargetLocaleID", "target_locale_id"),
	"scope_type":         metadata.NullableStringField("ScopeType", "scope_type"),
	"scope_id":           metadata.NullableStringField("ScopeID", "scope_id"),
	"assignee_type":      metadata.NullableStringField("AssigneeType", "assignee_type"),
	"assignee_id":        metadata.NullableStringField("AssigneeID", "assignee_id"),
	"source_snapshot_id": metadata.NullableStringField("SourceSnapshotID", "source_snapshot_id"),
	"priority":           metadata.IntField("Priority", "priority", "5"),
	"due_at":             metadata.NullableTimeField("DueAt", "due_at"),
	"status":             metadata.StringField("Status", "status", ""),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
