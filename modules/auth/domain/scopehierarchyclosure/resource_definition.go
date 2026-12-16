package scopehierarchyclosure

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "scope_hierarchy_closure"

var ResourceDefinition = metadata.BaseResource("ScopeHierarchyClosure", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"ancestor_node_id":   metadata.TextField("AncestorNodeID", "ancestor_node_id"),
	"depth":              metadata.IntField("Depth", "depth", ""),
	"descendant_node_id": metadata.TextField("DescendantNodeID", "descendant_node_id"),
	"hierarchy_version":  metadata.BigIntField("HierarchyVersion", "hierarchy_version", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
