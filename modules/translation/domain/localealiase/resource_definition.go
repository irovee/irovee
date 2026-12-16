package localealiase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "locale_aliases"

var ResourceDefinition = metadata.BaseResource("LocaleAliase", TableName, map[string]metadata.FieldDefinition{
	"alias_tag":           metadata.StringField("AliasTag", "alias_tag", ""),
	"canonical_locale_id": metadata.StringField("CanonicalLocaleID", "canonical_locale_id", ""),
	"alias_type":          metadata.StringField("AliasType", "alias_type", ""),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
})
