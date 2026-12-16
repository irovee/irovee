package retentiondecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_decisions"

var ResourceDefinition = metadata.BaseResource("RetentionDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"job_id":                 metadata.TextField("JobID", "job_id"),
	"module_key":             metadata.TextField("ModuleKey", "module_key"),
	"manifest_version":       metadata.TextField("ManifestVersion", "manifest_version"),
	"manifest_hash":          metadata.TextField("ManifestHash", "manifest_hash"),
	"step_key":               metadata.TextField("StepKey", "step_key"),
	"table_name":             metadata.TextField("TableName", "table_name"),
	"retention_class":        metadata.TextField("RetentionClass", "retention_class"),
	"snapshot_anchor":        metadata.TimeField("SnapshotAnchor", "snapshot_anchor"),
	"request_hash":           metadata.TextField("RequestHash", "request_hash"),
	"decision":               metadata.EnumField("Decision", "decision", []string{"retain", "dispose"}),
	"policy_version_id":      metadata.UUIDField("PolicyVersionID", "policy_version_id", true),
	"retain_until":           metadata.TimeField("RetainUntil", "retain_until"),
	"legal_hold_ids":         metadata.JSONField("LegalHoldIds", "legal_hold_ids"),
	"evidence_ref":           metadata.TextField("EvidenceRef", "evidence_ref"),
	"decision_digest":        metadata.TextField("DecisionDigest", "decision_digest"),
	"decided_at":             metadata.TimeField("DecidedAt", "decided_at"),
	"disposition":            metadata.EnumField("Disposition", "disposition", []string{"delete", "anonymize"}),
	"policy_id":              metadata.UUIDField("PolicyID", "policy_id", true),
	"policy_content_hash":    metadata.TextField("PolicyContentHash", "policy_content_hash"),
	"assignment_id":          metadata.UUIDField("AssignmentID", "assignment_id", true),
	"assignment_version":     metadata.BigIntField("AssignmentVersion", "assignment_version", false),
	"source_setting_version": metadata.BigIntField("SourceSettingVersion", "source_setting_version", false),
	"blocked_reason":         metadata.TextField("BlockedReason", "blocked_reason"),
})
