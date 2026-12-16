package scopenode

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "scope_nodes"

var ResourceDefinition = metadata.BaseResource("ScopeNode", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"hierarchy_version": metadata.BigIntField("HierarchyVersion", "hierarchy_version", false),
	"label":             metadata.StringField("Label", "label", ""),
	"parent_node_id":    metadata.TextField("ParentNodeID", "parent_node_id"),
	"scope_id":          metadata.UUIDField("ScopeID", "scope_id", false),
	"scope_type":        metadata.StringField("ScopeType", "scope_type", ""),
	"source_module":     metadata.StringField("SourceModule", "source_module", ""),
	"status":            metadata.StringField("Status", "status", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
})
