package importjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "import_jobs"

var ResourceDefinition = metadata.BaseResource("ImportJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"checksum_sha256": metadata.StringField("ChecksumSha256", "checksum_sha256", ""),
	"completed_at":    metadata.NullableTimeField("CompletedAt", "completed_at"),
	"content_type":    metadata.StringField("ContentType", "content_type", ""),
	"created_records": metadata.BigIntField("CreatedRecords", "created_records", false),
	"error_code":      metadata.NullableStringField("ErrorCode", "error_code"),
	"error_message":   metadata.TextField("ErrorMessage", "error_message"),
	"expires_at":      metadata.TimeField("ExpiresAt", "expires_at"),
	"file_name":       metadata.StringField("FileName", "file_name", ""),
	"invalid_rows":    metadata.BigIntField("InvalidRows", "invalid_rows", false),
	"mapping_json":    metadata.JSONField("MappingJson", "mapping_json"),
	"object_key":      metadata.StringField("ObjectKey", "object_key", ""),
	"options_json":    metadata.JSONField("OptionsJson", "options_json"),
	"processed_rows":  metadata.BigIntField("ProcessedRows", "processed_rows", false),
	"requested_by":    metadata.UUIDField("RequestedBy", "requested_by", false),
	"revision":        metadata.BigIntField("Revision", "revision", false),
	"started_at":      metadata.NullableTimeField("StartedAt", "started_at"),
	"status":          metadata.EnumField("Status", "status", []string{"uploading", "queued", "validating", "validated", "committing", "completed", "failed", "cancelled"}),
	"target_resource": metadata.EnumField("TargetResource", "target_resource", []string{"account", "contact", "lead", "opportunity"}),
	"total_rows":      metadata.BigIntField("TotalRows", "total_rows", false),
	"updated_records": metadata.BigIntField("UpdatedRecords", "updated_records", false),
	"valid_rows":      metadata.BigIntField("ValidRows", "valid_rows", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
