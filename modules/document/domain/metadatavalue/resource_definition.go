package metadatavalue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "metadata_values"

var ResourceDefinition = metadata.BaseResource("MetadataValue", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"record_id":         metadata.UUIDField("RecordID", "record_id", false),
	"schema_version_id": metadata.UUIDField("SchemaVersionID", "schema_version_id", false),
	"field_key":         metadata.StringField("FieldKey", "field_key", ""),
	"value_type":        metadata.EnumField("ValueType", "value_type", []string{"string", "number", "boolean", "date", "timestamp", "reference", "json"}),
	"value_json":        metadata.JSONField("ValueJson", "value_json"),
	"value_hash":        metadata.StringField("ValueHash", "value_hash", ""),
	"status":            metadata.StringField("Status", "status", ""),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
})
