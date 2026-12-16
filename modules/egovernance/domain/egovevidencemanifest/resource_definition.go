package egovevidencemanifest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_evidence_manifests"

var ResourceDefinition = metadata.BaseResource("EgovEvidenceManifest", TableName, map[string]metadata.FieldDefinition{
	"session_id":           metadata.UUIDField("SessionID", "session_id", false),
	"classification":       metadata.EnumField("Classification", "classification", []string{"IN_APP_CAPTURE", "SUPPORTING_MEDIA"}),
	"manifest_version":     metadata.IntField("ManifestVersion", "manifest_version", ""),
	"canonical_manifest":   metadata.JSONField("CanonicalManifest", "canonical_manifest"),
	"manifest_sha256":      metadata.StringField("ManifestSha256", "manifest_sha256", ""),
	"segment_count":        metadata.IntField("SegmentCount", "segment_count", ""),
	"total_bytes":          metadata.BigIntField("TotalBytes", "total_bytes", false),
	"document_package_ref": metadata.TextField("DocumentPackageRef", "document_package_ref"),
	"worm_policy_ref":      metadata.TextField("WormPolicyRef", "worm_policy_ref"),
	"sealed_at":            metadata.TimeField("SealedAt", "sealed_at"),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":           metadata.TextField("CreatedBy", "created_by"),
	"updated_by":           metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":            metadata.LegacyTenantField(false),
})
