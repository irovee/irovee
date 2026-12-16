package customfielddefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_field_definitions"

var ResourceDefinition = metadata.BaseResource("CustomFieldDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"active_version_id":        metadata.UUIDField("ActiveVersionID", "active_version_id", true),
	"code":                     metadata.StringField("Code", "code", ""),
	"entity_type":              metadata.StringField("EntityType", "entity_type", ""),
	"status":                   metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"version":                  metadata.BigIntField("Version", "version", false),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"active_version_reference": metadata.NullableBoolField("ActiveVersionReference", "active_version_reference"),
})
