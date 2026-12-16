package reservationgroup

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reservation_groups"

var ResourceDefinition = metadata.BaseResource("ReservationGroup", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"idempotency_key":               metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"payload_hash":                  metadata.StringField("PayloadHash", "payload_hash", ""),
	"status":                        metadata.EnumField("Status", "status", []string{"active", "committed", "released", "confirmed", "expired", "rejected"}),
	"owner_type":                    metadata.NullableStringField("OwnerType", "owner_type"),
	"owner_id":                      metadata.UUIDField("OwnerID", "owner_id", true),
	"expires_at":                    metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"row_version":                   metadata.BigIntField("RowVersion", "row_version", false),
	"recovery_status":               metadata.EnumField("RecoveryStatus", "recovery_status", []string{"none", "confirm", "defer", "compensation_required"}),
	"recovery_command_id":           metadata.UUIDField("RecoveryCommandID", "recovery_command_id", true),
	"recovery_reason":               metadata.TextField("RecoveryReason", "recovery_reason"),
	"recovery_source_evidence_refs": metadata.JSONField("RecoverySourceEvidenceRefs", "recovery_source_evidence_refs"),
	"recovery_request_digest":       metadata.NullableStringField("RecoveryRequestDigest", "recovery_request_digest"),
	"recovery_result_digest":        metadata.NullableStringField("RecoveryResultDigest", "recovery_result_digest"),
	"recovery_event_id":             metadata.UUIDField("RecoveryEventID", "recovery_event_id", true),
	"recovery_audit_event_id":       metadata.UUIDField("RecoveryAuditEventID", "recovery_audit_event_id", true),
})
