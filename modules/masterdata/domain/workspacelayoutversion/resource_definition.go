package workspacelayoutversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "workspace_layout_versions"

var ResourceDefinition = metadata.BaseResource("WorkspaceLayoutVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"layout_id":        metadata.UUIDField("LayoutID", "layout_id", false),
	"version_number":   metadata.IntField("VersionNumber", "version_number", ""),
	"revision":         metadata.IntField("Revision", "revision", "1"),
	"status":           metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "ARCHIVED"}),
	"spec_json":        metadata.JSONField("SpecJson", "spec_json"),
	"published_at":     metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":     metadata.UUIDField("PublishedBy", "published_by", true),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":          metadata.BigIntField("Version", "version", false),
	"is_referenceable": metadata.NullableBoolField("IsReferenceable", "is_referenceable"),
})
