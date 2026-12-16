package customrecord

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_records"

var ResourceDefinition = metadata.BaseResource("CustomRecord", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"module_id":                metadata.UUIDField("ModuleID", "module_id", false),
	"owner_id":                 metadata.UUIDField("OwnerID", "owner_id", false),
	"values_json":              metadata.JSONField("ValuesJson", "values_json"),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":                  metadata.BigIntField("Version", "version", false),
	"module_version_id":        metadata.UUIDField("ModuleVersionID", "module_version_id", false),
	"schema_format_version":    metadata.IntField("SchemaFormatVersion", "schema_format_version", ""),
	"migrated_from_version_id": metadata.UUIDField("MigratedFromVersionID", "migrated_from_version_id", true),
	"migrated_at":              metadata.NullableTimeField("MigratedAt", "migrated_at"),
	"migrated_by":              metadata.UUIDField("MigratedBy", "migrated_by", true),
})
