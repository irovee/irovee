package legalholdbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "legal_hold_bindings"

var ResourceDefinition = metadata.BaseResource("LegalHoldBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"record_id":             metadata.UUIDField("RecordID", "record_id", false),
	"audit_hold_ref":        metadata.StringField("AuditHoldRef", "audit_hold_ref", ""),
	"scope_digest":          metadata.StringField("ScopeDigest", "scope_digest", ""),
	"effective_at":          metadata.TimeField("EffectiveAt", "effective_at"),
	"released_at":           metadata.NullableTimeField("ReleasedAt", "released_at"),
	"decision_evidence_ref": metadata.StringField("DecisionEvidenceRef", "decision_evidence_ref", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
})
