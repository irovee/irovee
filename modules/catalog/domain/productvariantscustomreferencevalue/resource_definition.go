package productvariantscustomreferencevalue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_variants_custom_reference_values"

var ResourceDefinition = metadata.BaseResource("ProductVariantsCustomReferenceValue", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"product_variant_id":          metadata.UUIDField("ProductVariantID", "product_variant_id", false),
	"field_definition_id":         metadata.UUIDField("FieldDefinitionID", "field_definition_id", false),
	"field_definition_version_id": metadata.UUIDField("FieldDefinitionVersionID", "field_definition_version_id", false),
	"value_index":                 metadata.IntField("ValueIndex", "value_index", "0"),
	"reference_type":              metadata.EnumField("ReferenceType", "reference_type", []string{"LOOKUP_OPTION"}),
	"option_id":                   metadata.UUIDField("OptionID", "option_id", true),
	"file_id":                     metadata.UUIDField("FileID", "file_id", true),
	"referenced_entity_type":      metadata.NullableStringField("ReferencedEntityType", "referenced_entity_type"),
	"referenced_entity_id":        metadata.UUIDField("ReferencedEntityID", "referenced_entity_id", true),
	"display_value_snapshot":      metadata.TextField("DisplayValueSnapshot", "display_value_snapshot"),
	"schema_version":              metadata.IntField("SchemaVersion", "schema_version", "1"),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":                     metadata.BigIntField("Version", "version", false),
})
