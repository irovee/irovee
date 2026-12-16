package supplierevidenceref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_evidence_refs"

var ResourceDefinition = metadata.BaseResource("SupplierEvidenceRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"status":               metadata.StringField("Status", "status", ""),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":       metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":       metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":          metadata.UUIDField("SupplierID", "supplier_id", false),
	"onboarding_case_id":   metadata.UUIDField("OnboardingCaseID", "onboarding_case_id", true),
	"evidence_type":        metadata.StringField("EvidenceType", "evidence_type", ""),
	"document_version_ref": metadata.StringField("DocumentVersionRef", "document_version_ref", ""),
	"document_checksum":    metadata.StringField("DocumentChecksum", "document_checksum", ""),
	"issued_at":            metadata.NullableTimeField("IssuedAt", "issued_at"),
	"expires_at":           metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"verification_status":  metadata.StringField("VerificationStatus", "verification_status", ""),
	"verification_ref":     metadata.NullableStringField("VerificationRef", "verification_ref"),
})
