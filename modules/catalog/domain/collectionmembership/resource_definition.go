package collectionmembership

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "collection_memberships"

var ResourceDefinition = metadata.BaseResource("CollectionMembership", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"collection_version_id": metadata.UUIDField("CollectionVersionID", "collection_version_id", false),
	"position":              metadata.IntField("Position", "position", "0"),
	"product_version_id":    metadata.UUIDField("ProductVersionID", "product_version_id", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
