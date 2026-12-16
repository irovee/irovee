package aiassistanceref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "ai_assistance_refs"

var ResourceDefinition = metadata.BaseResource("AiAssistanceRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"case_id":         metadata.UUIDField("CaseID", "case_id", false),
	"ai_run_ref":      metadata.StringField("AiRunRef", "ai_run_ref", ""),
	"suggestion_type": metadata.StringField("SuggestionType", "suggestion_type", ""),
	"decision":        metadata.StringField("Decision", "decision", ""),
	"decided_by_ref":  metadata.NullableStringField("DecidedByRef", "decided_by_ref"),
	"version":         metadata.BigIntField("Version", "version", false),
})
