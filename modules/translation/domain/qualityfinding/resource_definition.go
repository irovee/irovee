package qualityfinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quality_findings"

var ResourceDefinition = metadata.BaseResource("QualityFinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"run_id":                  metadata.StringField("RunID", "run_id", ""),
	"translation_unit_id":     metadata.NullableStringField("TranslationUnitID", "translation_unit_id"),
	"translation_revision_id": metadata.NullableStringField("TranslationRevisionID", "translation_revision_id"),
	"rule_id":                 metadata.StringField("RuleID", "rule_id", ""),
	"category":                metadata.NullableStringField("Category", "category"),
	"severity":                metadata.NullableStringField("Severity", "severity"),
	"source_target_spans":     metadata.JSONField("SourceTargetSpans", "source_target_spans"),
	"message":                 metadata.TextField("Message", "message"),
	"blocking":                metadata.BoolField("Blocking", "blocking", "false"),
	"disposition":             metadata.NullableStringField("Disposition", "disposition"),
	"status":                  metadata.StringField("Status", "status", ""),
})
