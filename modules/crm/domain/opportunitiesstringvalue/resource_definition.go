package opportunitiesstringvalue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "opportunities_string_values"

var ResourceDefinition = metadata.BaseResource("OpportunitiesStringValue", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":      metadata.LegacyTenantField(false),
	"entity_id":      metadata.StringField("EntityID", "entity_id", ""),
	"attribute_code": metadata.StringField("AttributeCode", "attribute_code", ""),
	"value":          metadata.StringField("Value", "value", ""),
	"schema_version": metadata.IntField("SchemaVersion", "schema_version", "1"),
})
