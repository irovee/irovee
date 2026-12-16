package qualityprofilerule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quality_profile_rules"

var ResourceDefinition = metadata.BaseResource("QualityProfileRule", TableName, map[string]metadata.FieldDefinition{
	"profile_version_id": metadata.StringField("ProfileVersionID", "profile_version_id", ""),
	"quality_rule_id":    metadata.StringField("QualityRuleID", "quality_rule_id", ""),
	"severity":           metadata.NullableStringField("Severity", "severity"),
	"parameters_json":    metadata.JSONField("ParametersJson", "parameters_json"),
	"weight":             metadata.NumericField("Weight", "weight", true),
	"blocking":           metadata.BoolField("Blocking", "blocking", "false"),
	"enabled":            metadata.BoolField("Enabled", "enabled", "true"),
})
