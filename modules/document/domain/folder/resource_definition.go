package folder

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "folders"

var ResourceDefinition = metadata.BaseResource("Folder", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"folder_key":       metadata.StringField("FolderKey", "folder_key", ""),
	"name":             metadata.StringField("Name", "name", ""),
	"parent_folder_id": metadata.UUIDField("ParentFolderID", "parent_folder_id", true),
	"path_cache":       metadata.TextField("PathCache", "path_cache"),
	"depth":            metadata.IntField("Depth", "depth", "0"),
	"inheritance_mode": metadata.StringField("InheritanceMode", "inheritance_mode", ""),
	"status":           metadata.StringField("Status", "status", ""),
	"row_version":      metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
})
