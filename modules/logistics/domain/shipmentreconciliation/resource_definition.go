package shipmentreconciliation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_reconciliations"

var ResourceDefinition = metadata.BaseResource("ShipmentReconciliation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"shipment_id":             metadata.UUIDField("ShipmentID", "shipment_id", false),
	"provider_operation_ref":  metadata.StringField("ProviderOperationRef", "provider_operation_ref", ""),
	"expected_status":         metadata.StringField("ExpectedStatus", "expected_status", ""),
	"observed_status":         metadata.NullableStringField("ObservedStatus", "observed_status"),
	"attempt_count":           metadata.IntField("AttemptCount", "attempt_count", ""),
	"status":                  metadata.EnumField("Status", "status", []string{"pending", "matched", "failed"}),
	"reason_code":             metadata.TextField("ReasonCode", "reason_code"),
	"evidence_digest":         metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"checked_at":              metadata.TimeField("CheckedAt", "checked_at"),
	"command_id":              metadata.UUIDField("CommandID", "command_id", true),
	"shipment_version":        metadata.BigIntField("ShipmentVersion", "shipment_version", true),
	"source_evidence_refs":    metadata.JSONField("SourceEvidenceRefs", "source_evidence_refs"),
	"recovery_request_digest": metadata.NullableStringField("RecoveryRequestDigest", "recovery_request_digest"),
	"result_digest":           metadata.NullableStringField("ResultDigest", "result_digest"),
	"recovery_event_id":       metadata.UUIDField("RecoveryEventID", "recovery_event_id", true),
	"recovery_audit_event_id": metadata.UUIDField("RecoveryAuditEventID", "recovery_audit_event_id", true),
})
