package codekritiexamsession

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "codekriti_exam_sessions"

var ResourceDefinition = metadata.BaseResource("CodekritiExamSession", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"candidate_id":       metadata.StringField("CandidateID", "candidate_id", ""),
	"device_fingerprint": metadata.NullableStringField("DeviceFingerprint", "device_fingerprint"),
	"exam_version_id":    metadata.StringField("ExamVersionID", "exam_version_id", ""),
	"expires_at":         metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"risk_score":         metadata.FloatField("RiskScore", "risk_score", false),
	"session_manifest":   metadata.JSONField("SessionManifest", "session_manifest"),
	"started_at":         metadata.NullableTimeField("StartedAt", "started_at"),
	"status":             metadata.EnumField("Status", "status", []string{"created", "system_check", "identity_pending", "ready", "active", "paused", "submitted", "expired", "terminated"}),
	"submitted_at":       metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
