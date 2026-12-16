package organization

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "organizations"

var ResourceDefinition = metadata.BaseResource("Organization", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"code":              metadata.StringField("Code", "code", ""),
	"hierarchy_version": metadata.BigIntField("HierarchyVersion", "hierarchy_version", false),
	"metadata_json":     metadata.JSONField("MetadataJson", "metadata_json"),
	"name":              metadata.StringField("Name", "name", ""),
	"status":            metadata.StringField("Status", "status", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
})
