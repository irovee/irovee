package egovlegalholdsanddisposition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_legal_holds_and_dispositions"

var ResourceDefinition = metadata.BaseResource("EgovLegalHoldsAndDisposition", TableName, map[string]metadata.FieldDefinition{
	"case_id":            metadata.UUIDField("CaseID", "case_id", false),
	"record_scope":       metadata.EnumField("RecordScope", "record_scope", []string{"CASE", "EVIDENCE", "PUBLICATION", "TENANT"}),
	"action":             metadata.EnumField("Action", "action", []string{"HOLD_APPLIED", "HOLD_RELEASED", "DISPOSITION_APPROVED", "DISPOSED", "RESTORED"}),
	"policy_snapshot":    metadata.JSONField("PolicySnapshot", "policy_snapshot"),
	"document_hold_ref":  metadata.TextField("DocumentHoldRef", "document_hold_ref"),
	"base_purge_run_ref": metadata.TextField("BasePurgeRunRef", "base_purge_run_ref"),
	"audit_receipt_ref":  metadata.TextField("AuditReceiptRef", "audit_receipt_ref"),
	"effective_at":       metadata.TimeField("EffectiveAt", "effective_at"),
	"retain_until":       metadata.NullableTimeField("RetainUntil", "retain_until"),
	"completed_at":       metadata.NullableTimeField("CompletedAt", "completed_at"),
	"reason_code":        metadata.TextField("ReasonCode", "reason_code"),
	"result_digest":      metadata.NullableStringField("ResultDigest", "result_digest"),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":         metadata.TextField("CreatedBy", "created_by"),
	"updated_by":         metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":          metadata.LegacyTenantField(false),
})
