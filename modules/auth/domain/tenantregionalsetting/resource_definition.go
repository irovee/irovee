package tenantregionalsetting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_regional_settings"

var ResourceDefinition = metadata.BaseResource("TenantRegionalSetting", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"default_country_code":   metadata.NullableStringField("DefaultCountryCode", "default_country_code"),
	"default_currency_code":  metadata.NullableStringField("DefaultCurrencyCode", "default_currency_code"),
	"default_locale":         metadata.StringField("DefaultLocale", "default_locale", ""),
	"enabled_country_codes":  metadata.JSONField("EnabledCountryCodes", "enabled_country_codes"),
	"enabled_currency_codes": metadata.JSONField("EnabledCurrencyCodes", "enabled_currency_codes"),
	"enabled_locales":        metadata.JSONField("EnabledLocales", "enabled_locales"),
	"time_zone":              metadata.StringField("TimeZone", "time_zone", ""),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
