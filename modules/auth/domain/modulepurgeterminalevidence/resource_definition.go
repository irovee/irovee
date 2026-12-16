package modulepurgeterminalevidence

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "module_purge_terminal_evidence"

var ResourceDefinition = metadata.BaseResource("ModulePurgeTerminalEvidence", TableName, map[string]metadata.FieldDefinition{
	"event_id":                metadata.TextField("EventID", "event_id"),
	"job_id":                  metadata.UUIDField("JobID", "job_id", false),
	"attempt_id":              metadata.UUIDField("AttemptID", "attempt_id", false),
	"generation":              metadata.IntField("Generation", "generation", ""),
	"event_type":              metadata.EnumField("EventType", "event_type", []string{"auth.module_data.purge_failed"}),
	"outcome":                 metadata.TextField("Outcome", "outcome"),
	"tenant_id":               metadata.LegacyTenantField(false),
	"app_id":                  metadata.UUIDField("AppID", "app_id", false),
	"module_key":              metadata.TextField("ModuleKey", "module_key"),
	"source_module":           metadata.TextField("SourceModule", "source_module"),
	"manifest_version":        metadata.TextField("ManifestVersion", "manifest_version"),
	"manifest_hash":           metadata.TextField("ManifestHash", "manifest_hash"),
	"result_digest":           metadata.TextField("ResultDigest", "result_digest"),
	"deleted_rows":            metadata.BigIntField("DeletedRows", "deleted_rows", false),
	"anonymized_rows":         metadata.BigIntField("AnonymizedRows", "anonymized_rows", false),
	"retained_rows":           metadata.BigIntField("RetainedRows", "retained_rows", false),
	"retention_evidence_refs": metadata.JSONField("RetentionEvidenceRefs", "retention_evidence_refs"),
	"failed_step":             metadata.TextField("FailedStep", "failed_step"),
	"error_code":              metadata.TextField("ErrorCode", "error_code"),
	"attempt_count":           metadata.NullableIntField("AttemptCount", "attempt_count"),
	"occurred_at":             metadata.TimeField("OccurredAt", "occurred_at"),
	"received_at":             metadata.TimeField("ReceivedAt", "received_at"),
	"payload_json":            metadata.JSONField("PayloadJson", "payload_json"),
	"payload_digest":          metadata.TextField("PayloadDigest", "payload_digest"),
})
