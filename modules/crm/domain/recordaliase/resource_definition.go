package recordaliase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "record_aliases"

var ResourceDefinition = metadata.BaseResource("RecordAliase", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"crm_entity_id":    metadata.StringField("CrmEntityID", "crm_entity_id", ""),
	"alias_type":       metadata.StringField("AliasType", "alias_type", ""),
	"alias_value":      metadata.StringField("AliasValue", "alias_value", ""),
	"normalized_value": metadata.StringField("NormalizedValue", "normalized_value", ""),
	"source":           metadata.NullableStringField("Source", "source"),
	"effective_from":   metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"is_primary":       metadata.BoolField("IsPrimary", "is_primary", "false"),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
