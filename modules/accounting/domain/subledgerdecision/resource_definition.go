package subledgerdecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subledger_decisions"

var ResourceDefinition = metadata.BaseResource("SubledgerDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"fact_id":                       metadata.UUIDField("FactID", "fact_id", false),
	"source_event_id":               metadata.UUIDField("SourceEventID", "source_event_id", false),
	"source_module":                 metadata.StringField("SourceModule", "source_module", ""),
	"source_event_type":             metadata.StringField("SourceEventType", "source_event_type", ""),
	"source_event_version":          metadata.IntField("SourceEventVersion", "source_event_version", ""),
	"source_resource_type":          metadata.StringField("SourceResourceType", "source_resource_type", ""),
	"source_resource_id":            metadata.StringField("SourceResourceID", "source_resource_id", ""),
	"source_resource_version":       metadata.BigIntField("SourceResourceVersion", "source_resource_version", false),
	"fact_digest":                   metadata.StringField("FactDigest", "fact_digest", ""),
	"source_stream_id":              metadata.UUIDField("SourceStreamID", "source_stream_id", true),
	"journal_id":                    metadata.UUIDField("JournalID", "journal_id", true),
	"status":                        metadata.EnumField("Status", "status", []string{"accepted", "rejected"}),
	"reason_code":                   metadata.NullableStringField("ReasonCode", "reason_code"),
	"decided_at":                    metadata.TimeField("DecidedAt", "decided_at"),
	"recovery_status":               metadata.EnumField("RecoveryStatus", "recovery_status", []string{"none", "repost_requested", "compensation_required", "rejected"}),
	"recovery_version":              metadata.BigIntField("RecoveryVersion", "recovery_version", false),
	"recovery_command_id":           metadata.UUIDField("RecoveryCommandID", "recovery_command_id", true),
	"recovery_reason":               metadata.TextField("RecoveryReason", "recovery_reason"),
	"recovery_source_evidence_refs": metadata.JSONField("RecoverySourceEvidenceRefs", "recovery_source_evidence_refs"),
	"recovery_request_digest":       metadata.NullableStringField("RecoveryRequestDigest", "recovery_request_digest"),
	"recovery_result_digest":        metadata.NullableStringField("RecoveryResultDigest", "recovery_result_digest"),
	"recovery_event_id":             metadata.UUIDField("RecoveryEventID", "recovery_event_id", true),
	"recovery_audit_event_id":       metadata.UUIDField("RecoveryAuditEventID", "recovery_audit_event_id", true),
})
