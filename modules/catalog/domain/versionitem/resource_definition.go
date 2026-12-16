package versionitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "version_items"

var ResourceDefinition = metadata.BaseResource("VersionItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"catalog_version_id": metadata.UUIDField("CatalogVersionID", "catalog_version_id", false),
	"position":           metadata.IntField("Position", "position", "0"),
	"product_id":         metadata.UUIDField("ProductID", "product_id", false),
	"product_version_id": metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
