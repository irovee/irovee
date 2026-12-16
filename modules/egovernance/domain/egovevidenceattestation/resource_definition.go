package egovevidenceattestation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_evidence_attestations"

var ResourceDefinition = metadata.BaseResource("EgovEvidenceAttestation", TableName, map[string]metadata.FieldDefinition{
	"session_id":         metadata.UUIDField("SessionID", "session_id", false),
	"attestation_kind":   metadata.EnumField("AttestationKind", "attestation_kind", []string{"DEVICE", "CAPTURE_APP", "LOCATION", "SENSOR", "MANIFEST"}),
	"attestation_ref":    metadata.TextField("AttestationRef", "attestation_ref"),
	"attestation_digest": metadata.NullableStringField("AttestationDigest", "attestation_digest"),
	"result":             metadata.EnumField("Result", "result", []string{"VERIFIED", "DEGRADED", "FAILED", "UNAVAILABLE"}),
	"reason_codes":       metadata.JSONField("ReasonCodes", "reason_codes"),
	"assessed_at":        metadata.TimeField("AssessedAt", "assessed_at"),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":         metadata.TextField("CreatedBy", "created_by"),
	"updated_by":         metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":          metadata.LegacyTenantField(false),
})
