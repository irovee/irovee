package categoryversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "category_versions"

var ResourceDefinition = metadata.BaseResource("CategoryVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"category_id":              metadata.UUIDField("CategoryID", "category_id", false),
	"category_tree_version_id": metadata.UUIDField("CategoryTreeVersionID", "category_tree_version_id", false),
	"name":                     metadata.StringField("Name", "name", ""),
	"parent_category_id":       metadata.UUIDField("ParentCategoryID", "parent_category_id", true),
	"position":                 metadata.IntField("Position", "position", "0"),
	"slug":                     metadata.StringField("Slug", "slug", ""),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
