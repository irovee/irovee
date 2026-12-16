package egovcapturesession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_capture_sessions"

var ResourceDefinition = metadata.BaseResource("EgovCaptureSession", TableName, map[string]metadata.FieldDefinition{
	"challenge_nonce_hash":    metadata.StringField("ChallengeNonceHash", "challenge_nonce_hash", ""),
	"challenge_expires_at":    metadata.TimeField("ChallengeExpiresAt", "challenge_expires_at"),
	"device_attestation_ref":  metadata.TextField("DeviceAttestationRef", "device_attestation_ref"),
	"capture_policy_snapshot": metadata.JSONField("CapturePolicySnapshot", "capture_policy_snapshot"),
	"capture_policy_digest":   metadata.StringField("CapturePolicyDigest", "capture_policy_digest", ""),
	"resume_next_ordinal":     metadata.IntField("ResumeNextOrdinal", "resume_next_ordinal", "0"),
	"status":                  metadata.EnumField("Status", "status", []string{"ISSUED", "CAPTURING", "SEAL_PENDING", "SEALED", "EXPIRED", "QUARANTINED"}),
	"sealed_at":               metadata.NullableTimeField("SealedAt", "sealed_at"),
	"quarantine_reason_code":  metadata.TextField("QuarantineReasonCode", "quarantine_reason_code"),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":              metadata.TextField("CreatedBy", "created_by"),
	"updated_by":              metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":               metadata.LegacyTenantField(false),
})
