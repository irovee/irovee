package workspacelayout

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "workspace_layouts"

var ResourceDefinition = metadata.BaseResource("WorkspaceLayout", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"audience":                 metadata.EnumField("Audience", "audience", []string{"TENANT"}),
	"role_id":                  metadata.UUIDField("RoleID", "role_id", true),
	"priority":                 metadata.IntField("Priority", "priority", "0"),
	"active_version_id":        metadata.UUIDField("ActiveVersionID", "active_version_id", true),
	"status":                   metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":                  metadata.BigIntField("Version", "version", false),
	"active_version_reference": metadata.NullableBoolField("ActiveVersionReference", "active_version_reference"),
})
