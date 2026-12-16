package argumentschema

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "argument_schemas"

var ResourceDefinition = metadata.BaseResource("ArgumentSchema", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"schema_key":     metadata.StringField("SchemaKey", "schema_key", ""),
	"version":        metadata.BigIntField("Version", "version", false),
	"message_format": metadata.StringField("MessageFormat", "message_format", ""),
	"checksum":       metadata.NullableStringField("Checksum", "checksum"),
	"status":         metadata.StringField("Status", "status", ""),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
