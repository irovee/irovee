package record

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "records"

var ResourceDefinition = metadata.BaseResource("Record", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"app_id":             metadata.StringField("AppID", "app_id", ""),
	"object_key":         metadata.StringField("ObjectKey", "object_key", ""),
	"definition_version": metadata.IntField("DefinitionVersion", "definition_version", ""),
	"values_json":        metadata.JSONField("ValuesJson", "values_json"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":            metadata.BigIntField("Version", "version", false),
	"environment_key":    metadata.StringField("EnvironmentKey", "environment_key", ""),
})
