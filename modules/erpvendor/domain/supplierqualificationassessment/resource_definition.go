package supplierqualificationassessment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_qualification_assessments"

var ResourceDefinition = metadata.BaseResource("SupplierQualificationAssessment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"status":             metadata.StringField("Status", "status", ""),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":     metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":     metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":        metadata.UUIDField("SupplierID", "supplier_id", false),
	"supplier_site_id":   metadata.UUIDField("SupplierSiteID", "supplier_site_id", true),
	"scheme_version_ref": metadata.StringField("SchemeVersionRef", "scheme_version_ref", ""),
	"assessment_number":  metadata.StringField("AssessmentNumber", "assessment_number", ""),
	"evidence_digest":    metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"score":              metadata.NumericField("Score", "score", true),
	"decision":           metadata.NullableStringField("Decision", "decision"),
	"restriction_codes":  metadata.JSONField("RestrictionCodes", "restriction_codes"),
	"valid_until":        metadata.NullableTimeField("ValidUntil", "valid_until"),
	"decision_ref":       metadata.NullableStringField("DecisionRef", "decision_ref"),
})
