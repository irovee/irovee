package tenantlocale

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tenant_locales"

var ResourceDefinition = metadata.BaseResource("TenantLocale", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"locale_id":                   metadata.StringField("LocaleID", "locale_id", ""),
	"policy_version_id":           metadata.StringField("PolicyVersionID", "policy_version_id", ""),
	"enabled":                     metadata.BoolField("Enabled", "enabled", "true"),
	"translation_required":        metadata.BoolField("TranslationRequired", "translation_required", "true"),
	"machine_translation_allowed": metadata.BoolField("MachineTranslationAllowed", "machine_translation_allowed", "false"),
	"human_review_required":       metadata.BoolField("HumanReviewRequired", "human_review_required", "false"),
	"completion_threshold":        metadata.NumericField("CompletionThreshold", "completion_threshold", false),
	"rollout_percentage":          metadata.IntField("RolloutPercentage", "rollout_percentage", "100"),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":                      metadata.StringField("Status", "status", ""),
	"created_by":                  metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                  metadata.StringField("UpdatedBy", "updated_by", ""),
})
