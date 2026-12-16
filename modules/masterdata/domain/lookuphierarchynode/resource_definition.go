package lookuphierarchynode

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lookup_hierarchy_nodes"

var ResourceDefinition = metadata.BaseResource("LookupHierarchyNode", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"hierarchy_version_id": metadata.UUIDField("HierarchyVersionID", "hierarchy_version_id", false),
	"option_id":            metadata.UUIDField("OptionID", "option_id", false),
	"parent_option_id":     metadata.UUIDField("ParentOptionID", "parent_option_id", true),
	"ordinal":              metadata.IntField("Ordinal", "ordinal", "0"),
	"depth":                metadata.IntField("Depth", "depth", "0"),
	"path_digest":          metadata.StringField("PathDigest", "path_digest", ""),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
})
