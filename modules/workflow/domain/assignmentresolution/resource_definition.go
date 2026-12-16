package assignmentresolution

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assignment_resolutions"

var ResourceDefinition = metadata.BaseResource("AssignmentResolution", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"round_id":                  metadata.StringField("RoundID", "round_id", ""),
	"selector_key":              metadata.StringField("SelectorKey", "selector_key", ""),
	"selector_version":          metadata.IntField("SelectorVersion", "selector_version", ""),
	"provider_module":           metadata.StringField("ProviderModule", "provider_module", ""),
	"provider_contract_version": metadata.NullableIntField("ProviderContractVersion", "provider_contract_version"),
	"effective_at":              metadata.TimeField("EffectiveAt", "effective_at"),
	"status":                    metadata.EnumField("Status", "status", []string{"pending", "resolved", "blocked"}),
	"request_hash":              metadata.StringField("RequestHash", "request_hash", ""),
	"evidence_hash":             metadata.NullableStringField("EvidenceHash", "evidence_hash"),
	"evidence_json":             metadata.JSONField("EvidenceJson", "evidence_json"),
	"failure_code":              metadata.NullableStringField("FailureCode", "failure_code"),
	"failure_message":           metadata.TextField("FailureMessage", "failure_message"),
	"retryable":                 metadata.BoolField("Retryable", "retryable", "false"),
	"attempt":                   metadata.IntField("Attempt", "attempt", "1"),
	"resolved_at":               metadata.NullableTimeField("ResolvedAt", "resolved_at"),
})
