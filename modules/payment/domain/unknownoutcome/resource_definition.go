package unknownoutcome

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "unknown_outcomes"

var ResourceDefinition = metadata.BaseResource("UnknownOutcome", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"operation_type":          metadata.EnumField("OperationType", "operation_type", []string{"authorization", "capture", "refund", "void"}),
	"operation_id":            metadata.UUIDField("OperationID", "operation_id", false),
	"provider_operation_ref":  metadata.StringField("ProviderOperationRef", "provider_operation_ref", ""),
	"status":                  metadata.EnumField("Status", "status", []string{"pending", "resolved", "expired"}),
	"resolution_deadline":     metadata.TimeField("ResolutionDeadline", "resolution_deadline"),
	"resolved_outcome":        metadata.NullableStringField("ResolvedOutcome", "resolved_outcome"),
	"resolved_at":             metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"resolution_actor_id":     metadata.UUIDField("ResolutionActorID", "resolution_actor_id", true),
	"recovery_version":        metadata.BigIntField("RecoveryVersion", "recovery_version", false),
	"recovery_command_id":     metadata.UUIDField("RecoveryCommandID", "recovery_command_id", true),
	"recovery_reason":         metadata.TextField("RecoveryReason", "recovery_reason"),
	"source_evidence_refs":    metadata.JSONField("SourceEvidenceRefs", "source_evidence_refs"),
	"recovery_request_digest": metadata.NullableStringField("RecoveryRequestDigest", "recovery_request_digest"),
	"result_digest":           metadata.NullableStringField("ResultDigest", "result_digest"),
	"recovery_event_id":       metadata.UUIDField("RecoveryEventID", "recovery_event_id", true),
	"recovery_audit_event_id": metadata.UUIDField("RecoveryAuditEventID", "recovery_audit_event_id", true),
})
