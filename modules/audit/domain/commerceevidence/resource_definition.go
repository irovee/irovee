package commerceevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_evidence"

var ResourceDefinition = metadata.BaseResource("CommerceEvidence", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"command_id":      metadata.UUIDField("CommandID", "command_id", false),
	"kind":            metadata.EnumField("Kind", "kind", []string{"reconciliation", "operator_action"}),
	"owner_module":    metadata.EnumField("OwnerModule", "owner_module", []string{"base", "shopping", "sales", "payment", "billing", "accounting", "inventory", "tax", "logistics", "notification", "document", "workflow"}),
	"reason":          metadata.TextField("Reason", "reason"),
	"correlation_id":  metadata.UUIDField("CorrelationID", "correlation_id", false),
	"actor_ref":       metadata.TextField("ActorRef", "actor_ref"),
	"version":         metadata.BigIntField("Version", "version", false),
	"source_evidence": metadata.JSONField("SourceEvidence", "source_evidence"),
	"input_digest":    metadata.TextField("InputDigest", "input_digest"),
	"evidence_digest": metadata.TextField("EvidenceDigest", "evidence_digest"),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
})
