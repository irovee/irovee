package categorytree

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "category_trees"

var ResourceDefinition = metadata.BaseResource("CategoryTree", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"catalog_id":                   metadata.UUIDField("CatalogID", "catalog_id", false),
	"code":                         metadata.StringField("Code", "code", ""),
	"current_published_version_id": metadata.UUIDField("CurrentPublishedVersionID", "current_published_version_id", true),
	"name":                         metadata.StringField("Name", "name", ""),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
