package tenantlocalepolicyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_locale_policy_versions"

var ResourceDefinition = metadata.BaseResource("TenantLocalePolicyVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"policy_id":                  metadata.StringField("PolicyID", "policy_id", ""),
	"version":                    metadata.BigIntField("Version", "version", false),
	"default_locale_id":          metadata.NullableStringField("DefaultLocaleID", "default_locale_id"),
	"source_locale_id":           metadata.NullableStringField("SourceLocaleID", "source_locale_id"),
	"missing_translation_action": metadata.StringField("MissingTranslationAction", "missing_translation_action", ""),
	"stale_translation_action":   metadata.StringField("StaleTranslationAction", "stale_translation_action", ""),
	"runtime_fallback_policy_id": metadata.NullableStringField("RuntimeFallbackPolicyID", "runtime_fallback_policy_id"),
	"effective_from":             metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":               metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"published_at":               metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":               metadata.NullableStringField("PublishedBy", "published_by"),
	"status":                     metadata.StringField("Status", "status", ""),
})
