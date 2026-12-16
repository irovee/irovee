package localecatalog

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "locale_catalog"

var ResourceDefinition = metadata.BaseResource("LocaleCatalog", TableName, map[string]metadata.FieldDefinition{
	"canonical_tag":    metadata.StringField("CanonicalTag", "canonical_tag", ""),
	"language_id":      metadata.NullableStringField("LanguageID", "language_id"),
	"script_id":        metadata.NullableStringField("ScriptID", "script_id"),
	"region_id":        metadata.NullableStringField("RegionID", "region_id"),
	"variants_json":    metadata.JSONField("VariantsJson", "variants_json"),
	"extensions_json":  metadata.JSONField("ExtensionsJson", "extensions_json"),
	"direction":        metadata.StringField("Direction", "direction", ""),
	"cldr_version":     metadata.NullableStringField("CldrVersion", "cldr_version"),
	"plural_rule_id":   metadata.NullableStringField("PluralRuleID", "plural_rule_id"),
	"parent_locale_id": metadata.NullableStringField("ParentLocaleID", "parent_locale_id"),
	"active":           metadata.BoolField("Active", "active", "true"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
