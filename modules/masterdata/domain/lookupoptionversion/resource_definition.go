package lookupoptionversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lookup_option_versions"

var ResourceDefinition = metadata.BaseResource("LookupOptionVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"lookup_version_id":     metadata.UUIDField("LookupVersionID", "lookup_version_id", false),
	"option_id":             metadata.UUIDField("OptionID", "option_id", false),
	"option_code":           metadata.StringField("OptionCode", "option_code", ""),
	"label_translation_key": metadata.StringField("LabelTranslationKey", "label_translation_key", ""),
	"ordinal":               metadata.IntField("Ordinal", "ordinal", "0"),
	"replacement_option_id": metadata.UUIDField("ReplacementOptionID", "replacement_option_id", true),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
})
