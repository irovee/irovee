package opportunitiesnumbervalue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "opportunities_number_values"

var ResourceDefinition = metadata.BaseResource("OpportunitiesNumberValue", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":      metadata.LegacyTenantField(false),
	"entity_id":      metadata.StringField("EntityID", "entity_id", ""),
	"attribute_code": metadata.StringField("AttributeCode", "attribute_code", ""),
	"value":          metadata.FloatField("Value", "value", false),
	"schema_version": metadata.IntField("SchemaVersion", "schema_version", "1"),
})
