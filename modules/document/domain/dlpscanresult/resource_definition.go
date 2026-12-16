package dlpscanresult

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "dlp_scan_results"

var ResourceDefinition = metadata.BaseResource("DlpScanResult", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"blob_id":                 metadata.UUIDField("BlobID", "blob_id", false),
	"policy_ref":              metadata.StringField("PolicyRef", "policy_ref", ""),
	"policy_version":          metadata.StringField("PolicyVersion", "policy_version", ""),
	"result":                  metadata.EnumField("Result", "result", []string{"clear", "finding", "failed", "unknown"}),
	"finding_count":           metadata.IntField("FindingCount", "finding_count", "0"),
	"finding_digest":          metadata.StringField("FindingDigest", "finding_digest", ""),
	"scanned_at":              metadata.TimeField("ScannedAt", "scanned_at"),
	"raw_result_document_ref": metadata.NullableStringField("RawResultDocumentRef", "raw_result_document_ref"),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
})
