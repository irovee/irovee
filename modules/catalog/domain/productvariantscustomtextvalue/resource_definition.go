package productvariantscustomtextvalue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_variants_custom_text_values"

var ResourceDefinition = metadata.BaseResource("ProductVariantsCustomTextValue", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"product_variant_id":          metadata.UUIDField("ProductVariantID", "product_variant_id", false),
	"field_definition_id":         metadata.UUIDField("FieldDefinitionID", "field_definition_id", false),
	"field_definition_version_id": metadata.UUIDField("FieldDefinitionVersionID", "field_definition_version_id", false),
	"value_index":                 metadata.IntField("ValueIndex", "value_index", "0"),
	"value":                       metadata.TextField("Value", "value"),
	"is_encrypted":                metadata.BoolField("IsEncrypted", "is_encrypted", "false"),
	"value_hash":                  metadata.NullableStringField("ValueHash", "value_hash"),
	"masked_value":                metadata.TextField("MaskedValue", "masked_value"),
	"encryption_key_reference":    metadata.NullableStringField("EncryptionKeyReference", "encryption_key_reference"),
	"schema_version":              metadata.IntField("SchemaVersion", "schema_version", "1"),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"version":                     metadata.BigIntField("Version", "version", false),
})
