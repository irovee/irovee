package collectionversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "collection_versions"

var ResourceDefinition = metadata.BaseResource("CollectionVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"collection_id":  metadata.UUIDField("CollectionID", "collection_id", false),
	"description":    metadata.TextField("Description", "description"),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
	"status":         metadata.EnumField("Status", "status", []string{"draft", "published", "superseded"}),
	"title":          metadata.StringField("Title", "title", ""),
	"version_number": metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
