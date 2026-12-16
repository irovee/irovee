package importjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_jobs"

var ResourceDefinition = metadata.BaseResource("ImportJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"job_key":               metadata.StringField("JobKey", "job_key", ""),
	"manifest_document_ref": metadata.StringField("ManifestDocumentRef", "manifest_document_ref", ""),
	"manifest_checksum":     metadata.StringField("ManifestChecksum", "manifest_checksum", ""),
	"base_job_ref":          metadata.StringField("BaseJobRef", "base_job_ref", ""),
	"cursor_json":           metadata.JSONField("CursorJson", "cursor_json"),
	"processed_count":       metadata.BigIntField("ProcessedCount", "processed_count", false),
	"error_count":           metadata.BigIntField("ErrorCount", "error_count", false),
	"completed_at":          metadata.NullableTimeField("CompletedAt", "completed_at"),
	"failure_code":          metadata.NullableStringField("FailureCode", "failure_code"),
	"status":                metadata.StringField("Status", "status", ""),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
})
