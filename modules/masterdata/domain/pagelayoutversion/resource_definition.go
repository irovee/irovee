package pagelayoutversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "page_layout_versions"

var ResourceDefinition = metadata.BaseResource("PageLayoutVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"page_layout_id":        metadata.UUIDField("PageLayoutID", "page_layout_id", false),
	"version_number":        metadata.IntField("VersionNumber", "version_number", ""),
	"device_classes":        metadata.JSONField("DeviceClasses", "device_classes"),
	"workflow_instance_ref": metadata.NullableStringField("WorkflowInstanceRef", "workflow_instance_ref"),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":          metadata.UUIDField("PublishedBy", "published_by", true),
	"retired_at":            metadata.NullableTimeField("RetiredAt", "retired_at"),
	"status":                metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "RETIRED"}),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
})
