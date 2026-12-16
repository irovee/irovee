package dimensionvalue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "dimension_values"

var ResourceDefinition = metadata.BaseResource("DimensionValue", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"code":               metadata.StringField("Code", "code", ""),
	"dimension_id":       metadata.UUIDField("DimensionID", "dimension_id", false),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"external_reference": metadata.NullableStringField("ExternalReference", "external_reference"),
	"legal_entity_id":    metadata.UUIDField("LegalEntityID", "legal_entity_id", true),
	"metadata_json":      metadata.JSONField("MetadataJson", "metadata_json"),
	"name":               metadata.StringField("Name", "name", ""),
	"parent_value_id":    metadata.UUIDField("ParentValueID", "parent_value_id", true),
	"status":             metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":            metadata.BigIntField("Version", "version", false),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
