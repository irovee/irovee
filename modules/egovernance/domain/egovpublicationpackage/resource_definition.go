package egovpublicationpackage

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_publication_packages"

var ResourceDefinition = metadata.BaseResource("EgovPublicationPackage", TableName, map[string]metadata.FieldDefinition{
	"case_id":                 metadata.UUIDField("CaseID", "case_id", false),
	"derivative_id":           metadata.UUIDField("DerivativeID", "derivative_id", false),
	"package_version":         metadata.IntField("PackageVersion", "package_version", ""),
	"narrative":               metadata.JSONField("Narrative", "narrative"),
	"authenticity_label":      metadata.EnumField("AuthenticityLabel", "authenticity_label", []string{"CAPTURE_INTEGRITY_VERIFIED", "EDITED_DERIVATIVE", "SOURCE_UNVERIFIED", "CLAIM_UNVERIFIED"}),
	"label_explanation":       metadata.TextField("LabelExplanation", "label_explanation"),
	"agency_response_version": metadata.NullableIntField("AgencyResponseVersion", "agency_response_version"),
	"legal_review_id":         metadata.UUIDField("LegalReviewID", "legal_review_id", false),
	"policy_review_id":        metadata.UUIDField("PolicyReviewID", "policy_review_id", false),
	"package_digest":          metadata.StringField("PackageDigest", "package_digest", ""),
	"approved_at":             metadata.TimeField("ApprovedAt", "approved_at"),
	"supersedes_package_id":   metadata.UUIDField("SupersedesPackageID", "supersedes_package_id", true),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":              metadata.TextField("CreatedBy", "created_by"),
	"updated_by":              metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":               metadata.LegacyTenantField(false),
})
