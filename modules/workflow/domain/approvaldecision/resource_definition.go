package approvaldecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "approval_decisions"

var ResourceDefinition = metadata.BaseResource("ApprovalDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"instance_id":            metadata.StringField("InstanceID", "instance_id", ""),
	"round_id":               metadata.StringField("RoundID", "round_id", ""),
	"aggregation_id":         metadata.StringField("AggregationID", "aggregation_id", ""),
	"outcome":                metadata.EnumField("Outcome", "outcome", []string{"approved", "rejected", "changes_requested", "cancelled", "stale"}),
	"subject_version":        metadata.StringField("SubjectVersion", "subject_version", ""),
	"approval_input_digest":  metadata.StringField("ApprovalInputDigest", "approval_input_digest", ""),
	"evidence_hash":          metadata.StringField("EvidenceHash", "evidence_hash", ""),
	"supersedes_decision_id": metadata.NullableStringField("SupersedesDecisionID", "supersedes_decision_id"),
	"is_current":             metadata.BoolField("IsCurrent", "is_current", "true"),
	"decided_at":             metadata.TimeField("DecidedAt", "decided_at"),
})
