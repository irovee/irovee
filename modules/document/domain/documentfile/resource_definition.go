package documentfile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "document_files"

var ResourceDefinition = metadata.BaseResource("DocumentFile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"code":                metadata.StringField("Code", "code", ""),
	"description":         metadata.TextField("Description", "description"),
	"metadata_json":       metadata.JSONField("MetadataJson", "metadata_json"),
	"name":                metadata.StringField("Name", "name", ""),
	"status":              metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":          metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":          metadata.StringField("UpdatedBy", "updated_by", ""),
	"checksum":            metadata.StringField("Checksum", "checksum", ""),
	"file_size_bytes":     metadata.BigIntField("FileSizeBytes", "file_size_bytes", false),
	"malware_scan_status": metadata.EnumField("MalwareScanStatus", "malware_scan_status", []string{"PENDING", "CLEAN", "INFECTED", "FAILED"}),
	"mime_type":           metadata.StringField("MimeType", "mime_type", ""),
	"original_filename":   metadata.StringField("OriginalFilename", "original_filename", ""),
	"scanned_at":          metadata.NullableTimeField("ScannedAt", "scanned_at"),
})
