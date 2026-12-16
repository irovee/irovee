package employeedocumentversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_document_versions"

var ResourceDefinition = metadata.BaseResource("EmployeeDocumentVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"checksum":             metadata.StringField("Checksum", "checksum", ""),
	"comments":             metadata.TextField("Comments", "comments"),
	"employee_document_id": metadata.UUIDField("EmployeeDocumentID", "employee_document_id", false),
	"file_id":              metadata.UUIDField("FileID", "file_id", false),
	"file_size_bytes":      metadata.BigIntField("FileSizeBytes", "file_size_bytes", false),
	"malware_scan_status":  metadata.EnumField("MalwareScanStatus", "malware_scan_status", []string{"PENDING", "CLEAN", "INFECTED", "FAILED"}),
	"mime_type":            metadata.StringField("MimeType", "mime_type", ""),
	"original_filename":    metadata.StringField("OriginalFilename", "original_filename", ""),
	"uploaded_at":          metadata.TimeField("UploadedAt", "uploaded_at"),
	"uploaded_by":          metadata.UUIDField("UploadedBy", "uploaded_by", false),
	"version_number":       metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
