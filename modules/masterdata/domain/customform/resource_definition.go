package customform

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_forms"

var ResourceDefinition = metadata.BaseResource("CustomForm", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"active_version_id":        metadata.UUIDField("ActiveVersionID", "active_version_id", true),
	"code":                     metadata.StringField("Code", "code", ""),
	"description":              metadata.TextField("Description", "description"),
	"module_key":               metadata.StringField("ModuleKey", "module_key", ""),
	"name":                     metadata.StringField("Name", "name", ""),
	"resource_key":             metadata.StringField("ResourceKey", "resource_key", ""),
	"status":                   metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"version":                  metadata.BigIntField("Version", "version", false),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"active_version_reference": metadata.NullableBoolField("ActiveVersionReference", "active_version_reference"),
})
