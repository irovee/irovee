package productbundle

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_bundles"

var ResourceDefinition = metadata.BaseResource("ProductBundle", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"current_version_id": metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"key":                metadata.StringField("Key", "key", ""),
	"kind":               metadata.EnumField("Kind", "kind", []string{"bundle", "kit"}),
	"name":               metadata.StringField("Name", "name", ""),
	"product_id":         metadata.UUIDField("ProductID", "product_id", false),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "ready", "published", "retired"}),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
