package importrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_requests"

var ResourceDefinition = metadata.BaseResource("ImportRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"request_key":         metadata.StringField("RequestKey", "request_key", ""),
	"domain_code":         metadata.StringField("DomainCode", "domain_code", ""),
	"source_document_ref": metadata.StringField("SourceDocumentRef", "source_document_ref", ""),
	"source_checksum":     metadata.StringField("SourceChecksum", "source_checksum", ""),
	"schema_version":      metadata.StringField("SchemaVersion", "schema_version", ""),
	"base_job_ref":        metadata.StringField("BaseJobRef", "base_job_ref", ""),
	"cursor_json":         metadata.JSONField("CursorJson", "cursor_json"),
	"processed_count":     metadata.BigIntField("ProcessedCount", "processed_count", false),
	"error_count":         metadata.BigIntField("ErrorCount", "error_count", false),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
	"failure_code":        metadata.NullableStringField("FailureCode", "failure_code"),
	"status":              metadata.EnumField("Status", "status", []string{"PENDING", "VALIDATING", "RUNNING", "COMPLETED", "FAILED", "CANCELLED"}),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":         metadata.BigIntField("RowVersion", "row_version", false),
})
