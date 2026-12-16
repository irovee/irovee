package egovconsentreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_consent_receipts"

var ResourceDefinition = metadata.BaseResource("EgovConsentReceipt", TableName, map[string]metadata.FieldDefinition{
	"case_id":           metadata.UUIDField("CaseID", "case_id", false),
	"purpose_code":      metadata.TextField("PurposeCode", "purpose_code"),
	"notice_version":    metadata.TextField("NoticeVersion", "notice_version"),
	"decision":          metadata.EnumField("Decision", "decision", []string{"GRANTED", "DENIED", "WITHDRAWN", "NOT_REQUIRED"}),
	"scope_snapshot":    metadata.JSONField("ScopeSnapshot", "scope_snapshot"),
	"subject_actor_ref": metadata.TextField("SubjectActorRef", "subject_actor_ref"),
	"evidence_digest":   metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"decided_at":        metadata.TimeField("DecidedAt", "decided_at"),
	"expires_at":        metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"supersedes_id":     metadata.UUIDField("SupersedesID", "supersedes_id", true),
	"row_version":       metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":         metadata.LegacyTenantField(false),
})
