package categorytreeversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "category_tree_versions"

var ResourceDefinition = metadata.BaseResource("CategoryTreeVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"category_tree_id": metadata.UUIDField("CategoryTreeID", "category_tree_id", false),
	"row_version":      metadata.BigIntField("RowVersion", "row_version", false),
	"status":           metadata.EnumField("Status", "status", []string{"draft", "published", "superseded"}),
	"version_number":   metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
