package lookuphierarchy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lookup_hierarchies"

var ResourceDefinition = metadata.BaseResource("LookupHierarchy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"hierarchy_key":      metadata.StringField("HierarchyKey", "hierarchy_key", ""),
	"lookup_id":          metadata.UUIDField("LookupID", "lookup_id", false),
	"name":               metadata.StringField("Name", "name", ""),
	"current_version_id": metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
})
