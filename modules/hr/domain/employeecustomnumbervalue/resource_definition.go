package employeecustomnumbervalue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_custom_number_values"

var ResourceDefinition = metadata.BaseResource("EmployeeCustomNumberValue", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"employee_id":                 metadata.UUIDField("EmployeeID", "employee_id", false),
	"field_definition_id":         metadata.UUIDField("FieldDefinitionID", "field_definition_id", false),
	"field_definition_version_id": metadata.UUIDField("FieldDefinitionVersionID", "field_definition_version_id", false),
	"value_index":                 metadata.IntField("ValueIndex", "value_index", "0"),
	"value_type":                  metadata.EnumField("ValueType", "value_type", []string{"INTEGER", "DECIMAL", "MONEY", "PERCENTAGE", "BOOLEAN"}),
	"value":                       metadata.NumericField("Value", "value", false),
	"schema_version":              metadata.IntField("SchemaVersion", "schema_version", "1"),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":                     metadata.BigIntField("Version", "version", false),
})
