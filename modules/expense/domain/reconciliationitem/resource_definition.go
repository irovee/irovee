package reconciliationitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_items"

var ResourceDefinition = metadata.BaseResource("ReconciliationItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"reconciliation_key": metadata.StringField("ReconciliationKey", "reconciliation_key", ""),
	"subject_type":       metadata.StringField("SubjectType", "subject_type", ""),
	"subject_id":         metadata.UUIDField("SubjectID", "subject_id", false),
	"expected_digest":    metadata.StringField("ExpectedDigest", "expected_digest", ""),
	"observed_digest":    metadata.NullableStringField("ObservedDigest", "observed_digest"),
	"difference_code":    metadata.NullableStringField("DifferenceCode", "difference_code"),
	"resolution_status":  metadata.EnumField("ResolutionStatus", "resolution_status", []string{"open", "matched", "accepted_difference", "reprocessed", "failed"}),
	"resolved_by_ref":    metadata.NullableStringField("ResolvedByRef", "resolved_by_ref"),
	"resolved_at":        metadata.NullableTimeField("ResolvedAt", "resolved_at"),
	"evidence_ref":       metadata.NullableStringField("EvidenceRef", "evidence_ref"),
	"status":             metadata.EnumField("Status", "status", []string{"open", "resolved", "failed"}),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":     metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":     metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
