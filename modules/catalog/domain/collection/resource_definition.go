package collection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "collections"

var ResourceDefinition = metadata.BaseResource("Collection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"catalog_id":                   metadata.UUIDField("CatalogID", "catalog_id", false),
	"code":                         metadata.StringField("Code", "code", ""),
	"current_published_version_id": metadata.UUIDField("CurrentPublishedVersionID", "current_published_version_id", true),
	"name":                         metadata.StringField("Name", "name", ""),
	"row_version":                  metadata.BigIntField("RowVersion", "row_version", false),
	"status":                       metadata.EnumField("Status", "status", []string{"active", "retired"}),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
