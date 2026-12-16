package messageargument

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "message_arguments"

var ResourceDefinition = metadata.BaseResource("MessageArgument", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"schema_id":              metadata.StringField("SchemaID", "schema_id", ""),
	"argument_name":          metadata.StringField("ArgumentName", "argument_name", ""),
	"argument_type":          metadata.StringField("ArgumentType", "argument_type", ""),
	"required":               metadata.BoolField("Required", "required", "true"),
	"format_style":           metadata.NullableStringField("FormatStyle", "format_style"),
	"allowed_values_json":    metadata.JSONField("AllowedValuesJson", "allowed_values_json"),
	"example_value_redacted": metadata.TextField("ExampleValueRedacted", "example_value_redacted"),
	"description":            metadata.TextField("Description", "description"),
})
