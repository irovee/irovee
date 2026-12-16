package retentionbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_bindings"

var ResourceDefinition = metadata.BaseResource("RetentionBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"record_id":             metadata.UUIDField("RecordID", "record_id", false),
	"audit_policy_ref":      metadata.StringField("AuditPolicyRef", "audit_policy_ref", ""),
	"audit_policy_version":  metadata.StringField("AuditPolicyVersion", "audit_policy_version", ""),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"eligible_at":           metadata.NullableTimeField("EligibleAt", "eligible_at"),
	"decision_evidence_ref": metadata.StringField("DecisionEvidenceRef", "decision_evidence_ref", ""),
	"status":                metadata.StringField("Status", "status", ""),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
})
