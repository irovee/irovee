package exportjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "export_jobs"

var ResourceDefinition = metadata.BaseResource("ExportJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                         metadata.LegacyTenantField(false),
	"artifact_ref":                      metadata.NullableStringField("ArtifactRef", "artifact_ref"),
	"completed_at":                      metadata.NullableTimeField("CompletedAt", "completed_at"),
	"download_url":                      metadata.NullableStringField("DownloadUrl", "download_url"),
	"error_message":                     metadata.TextField("ErrorMessage", "error_message"),
	"site_id":                           metadata.StringField("SiteID", "site_id", ""),
	"site_version_id":                   metadata.StringField("SiteVersionID", "site_version_id", ""),
	"status":                            metadata.EnumField("Status", "status", []string{"queued", "preflight", "building", "validating", "completed", "failed", "cancelled"}),
	"validation_report":                 metadata.JSONField("ValidationReport", "validation_report"),
	"deleted_at":                        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":                        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                        metadata.StringField("UpdatedBy", "updated_by", ""),
	"operation_type":                    metadata.StringField("OperationType", "operation_type", ""),
	"expected_version":                  metadata.BigIntField("ExpectedVersion", "expected_version", false),
	"row_version":                       metadata.BigIntField("RowVersion", "row_version", false),
	"base_job_id":                       metadata.UUIDField("BaseJobID", "base_job_id", true),
	"base_job_run_id":                   metadata.UUIDField("BaseJobRunID", "base_job_run_id", true),
	"correlation_id":                    metadata.UUIDField("CorrelationID", "correlation_id", false),
	"idempotency_key":                   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"requested_at":                      metadata.TimeField("RequestedAt", "requested_at"),
	"started_at":                        metadata.NullableTimeField("StartedAt", "started_at"),
	"failed_at":                         metadata.NullableTimeField("FailedAt", "failed_at"),
	"cancelled_at":                      metadata.NullableTimeField("CancelledAt", "cancelled_at"),
	"cancellation_requested_at":         metadata.NullableTimeField("CancellationRequestedAt", "cancellation_requested_at"),
	"retry_of_operation_id":             metadata.UUIDField("RetryOfOperationID", "retry_of_operation_id", true),
	"error_code":                        metadata.NullableStringField("ErrorCode", "error_code"),
	"error_reference":                   metadata.NullableStringField("ErrorReference", "error_reference"),
	"artifact_document_id":              metadata.UUIDField("ArtifactDocumentID", "artifact_document_id", true),
	"artifact_object_reference":         metadata.NullableStringField("ArtifactObjectReference", "artifact_object_reference"),
	"artifact_sha256":                   metadata.NullableStringField("ArtifactSha256", "artifact_sha256"),
	"artifact_size_bytes":               metadata.BigIntField("ArtifactSizeBytes", "artifact_size_bytes", true),
	"artifact_media_type":               metadata.NullableStringField("ArtifactMediaType", "artifact_media_type"),
	"artifact_source_version":           metadata.NullableStringField("ArtifactSourceVersion", "artifact_source_version"),
	"artifact_retention_status":         metadata.NullableStringField("ArtifactRetentionStatus", "artifact_retention_status"),
	"artifact_encryption_key_reference": metadata.NullableStringField("ArtifactEncryptionKeyReference", "artifact_encryption_key_reference"),
	"artifact_signing_key_reference":    metadata.NullableStringField("ArtifactSigningKeyReference", "artifact_signing_key_reference"),
})
