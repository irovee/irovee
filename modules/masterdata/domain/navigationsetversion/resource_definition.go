package navigationsetversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "navigation_set_versions"

var ResourceDefinition = metadata.BaseResource("NavigationSetVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"navigation_set_id":     metadata.UUIDField("NavigationSetID", "navigation_set_id", false),
	"version_number":        metadata.IntField("VersionNumber", "version_number", ""),
	"workflow_instance_ref": metadata.NullableStringField("WorkflowInstanceRef", "workflow_instance_ref"),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":          metadata.UUIDField("PublishedBy", "published_by", true),
	"retired_at":            metadata.NullableTimeField("RetiredAt", "retired_at"),
	"status":                metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "RETIRED"}),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
})
