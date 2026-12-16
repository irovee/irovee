package tenantsetting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_settings"

var ResourceDefinition = metadata.BaseResource("TenantSetting", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"default_locale_id":         metadata.NullableStringField("DefaultLocaleID", "default_locale_id"),
	"source_locale_id":          metadata.NullableStringField("SourceLocaleID", "source_locale_id"),
	"pseudo_locale_enabled":     metadata.BoolField("PseudoLocaleEnabled", "pseudo_locale_enabled", "false"),
	"current_policy_version_id": metadata.NullableStringField("CurrentPolicyVersionID", "current_policy_version_id"),
	"created_by":                metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                metadata.StringField("UpdatedBy", "updated_by", ""),
	"row_version":               metadata.BigIntField("RowVersion", "row_version", false),
})
