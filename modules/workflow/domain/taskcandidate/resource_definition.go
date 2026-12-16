package taskcandidate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "task_candidates"

var ResourceDefinition = metadata.BaseResource("TaskCandidate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"task_id":                   metadata.StringField("TaskID", "task_id", ""),
	"candidate_type":            metadata.StringField("CandidateType", "candidate_type", ""),
	"candidate_key":             metadata.StringField("CandidateKey", "candidate_key", ""),
	"resolved_user_id":          metadata.NullableStringField("ResolvedUserID", "resolved_user_id"),
	"selector_version":          metadata.NullableIntField("SelectorVersion", "selector_version"),
	"resolver_provider":         metadata.NullableStringField("ResolverProvider", "resolver_provider"),
	"resolver_contract_version": metadata.NullableIntField("ResolverContractVersion", "resolver_contract_version"),
	"resolution_evidence":       metadata.JSONField("ResolutionEvidence", "resolution_evidence"),
	"resolution_hash":           metadata.NullableStringField("ResolutionHash", "resolution_hash"),
	"resolved_at":               metadata.NullableTimeField("ResolvedAt", "resolved_at"),
})
