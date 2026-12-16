package exportmanifest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "export_manifests"

var ResourceDefinition = metadata.BaseResource("ExportManifest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"export_job_id":         metadata.UUIDField("ExportJobID", "export_job_id", false),
	"manifest_document_ref": metadata.StringField("ManifestDocumentRef", "manifest_document_ref", ""),
	"manifest_checksum":     metadata.StringField("ManifestChecksum", "manifest_checksum", ""),
	"item_count":            metadata.BigIntField("ItemCount", "item_count", false),
	"total_size_bytes":      metadata.BigIntField("TotalSizeBytes", "total_size_bytes", false),
	"signed_at":             metadata.TimeField("SignedAt", "signed_at"),
	"signature_ref":         metadata.StringField("SignatureRef", "signature_ref", ""),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
})
