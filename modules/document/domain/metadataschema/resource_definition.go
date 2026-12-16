package metadataschema

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "metadata_schemas"

var ResourceDefinition = metadata.BaseResource("MetadataSchema", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"schema_key":         metadata.StringField("SchemaKey", "schema_key", ""),
	"name":               metadata.StringField("Name", "name", ""),
	"current_version_id": metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"status":             metadata.StringField("Status", "status", ""),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
})
