package locale

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "locales"

var ResourceDefinition = metadata.BaseResource("Locale", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"locale_tag":          metadata.StringField("LocaleTag", "locale_tag", ""),
	"language_id":         metadata.UUIDField("LanguageID", "language_id", false),
	"script_id":           metadata.UUIDField("ScriptID", "script_id", true),
	"region_id":           metadata.UUIDField("RegionID", "region_id", true),
	"direction":           metadata.EnumField("Direction", "direction", []string{"LTR", "RTL"}),
	"canonical_locale_id": metadata.UUIDField("CanonicalLocaleID", "canonical_locale_id", true),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":              metadata.StringField("Status", "status", ""),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
})
