package catalogitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "catalog_items"

var ResourceDefinition = metadata.BaseResource("CatalogItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"blocks_global": metadata.BoolField("BlocksGlobal", "blocks_global", "false"),
	"catalog_type":  metadata.StringField("CatalogType", "catalog_type", ""),
	"code":          metadata.StringField("Code", "code", ""),
	"label":         metadata.StringField("Label", "label", ""),
	"status":        metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"created_by":    metadata.TextField("CreatedBy", "created_by"),
	"updated_by":    metadata.TextField("UpdatedBy", "updated_by"),
})
