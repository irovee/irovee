package supplierscreeningfinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_screening_findings"

var ResourceDefinition = metadata.BaseResource("SupplierScreeningFinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"status":               metadata.StringField("Status", "status", ""),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":       metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":       metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"screening_run_id":     metadata.UUIDField("ScreeningRunID", "screening_run_id", false),
	"finding_type":         metadata.StringField("FindingType", "finding_type", ""),
	"severity":             metadata.StringField("Severity", "severity", ""),
	"subject_digest":       metadata.StringField("SubjectDigest", "subject_digest", ""),
	"provider_finding_ref": metadata.NullableStringField("ProviderFindingRef", "provider_finding_ref"),
	"disposition":          metadata.NullableStringField("Disposition", "disposition"),
	"decision_ref":         metadata.NullableStringField("DecisionRef", "decision_ref"),
	"resolved_at":          metadata.NullableTimeField("ResolvedAt", "resolved_at"),
})
