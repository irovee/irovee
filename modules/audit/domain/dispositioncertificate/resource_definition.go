package dispositioncertificate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "disposition_certificates"

var ResourceDefinition = metadata.BaseResource("DispositionCertificate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"retention_run_id":  metadata.UUIDField("RetentionRunID", "retention_run_id", false),
	"policy_version_id": metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"cutoff_at":         metadata.TimeField("CutoffAt", "cutoff_at"),
	"disposed_count":    metadata.BigIntField("DisposedCount", "disposed_count", false),
	"held_count":        metadata.BigIntField("HeldCount", "held_count", false),
	"evidence_digest":   metadata.TextField("EvidenceDigest", "evidence_digest"),
	"issued_at":         metadata.TimeField("IssuedAt", "issued_at"),
})
