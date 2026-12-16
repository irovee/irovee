package qualityprofileversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quality_profile_versions"

var ResourceDefinition = metadata.BaseResource("QualityProfileVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"profile_id":             metadata.StringField("ProfileID", "profile_id", ""),
	"version":                metadata.BigIntField("Version", "version", false),
	"scoring_model":          metadata.NullableStringField("ScoringModel", "scoring_model"),
	"pass_threshold":         metadata.NumericField("PassThreshold", "pass_threshold", true),
	"warn_threshold":         metadata.NumericField("WarnThreshold", "warn_threshold", true),
	"enabled_rule_sets_json": metadata.JSONField("EnabledRuleSetsJson", "enabled_rule_sets_json"),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":                 metadata.StringField("Status", "status", ""),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
