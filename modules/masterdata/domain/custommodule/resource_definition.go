package custommodule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_modules"

var ResourceDefinition = metadata.BaseResource("CustomModule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"module_key":               metadata.StringField("ModuleKey", "module_key", ""),
	"slug":                     metadata.StringField("Slug", "slug", ""),
	"status":                   metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "PUBLISHED", "ARCHIVED"}),
	"active_version_id":        metadata.UUIDField("ActiveVersionID", "active_version_id", true),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":                  metadata.BigIntField("Version", "version", false),
	"active_version_reference": metadata.NullableBoolField("ActiveVersionReference", "active_version_reference"),
})
