package localesetting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "locale_settings"

var ResourceDefinition = metadata.BaseResource("LocaleSetting", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"enabled_locales": metadata.JSONField("EnabledLocales", "enabled_locales"),
	"default_locale":  metadata.StringField("DefaultLocale", "default_locale", ""),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
