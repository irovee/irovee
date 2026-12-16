package publicationjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "publication_jobs"

var ResourceDefinition = metadata.BaseResource("PublicationJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"artifact_document_id":      metadata.UUIDField("ArtifactDocumentID", "artifact_document_id", true),
	"attempt_count":             metadata.IntField("AttemptCount", "attempt_count", "0"),
	"base_job_id":               metadata.UUIDField("BaseJobID", "base_job_id", true),
	"base_job_run_id":           metadata.UUIDField("BaseJobRunID", "base_job_run_id", true),
	"cancellation_requested_at": metadata.NullableTimeField("CancellationRequestedAt", "cancellation_requested_at"),
	"cancelled_at":              metadata.NullableTimeField("CancelledAt", "cancelled_at"),
	"catalog_version_id":        metadata.UUIDField("CatalogVersionID", "catalog_version_id", false),
	"channel_projection_id":     metadata.UUIDField("ChannelProjectionID", "channel_projection_id", false),
	"completed_at":              metadata.NullableTimeField("CompletedAt", "completed_at"),
	"correlation_id":            metadata.UUIDField("CorrelationID", "correlation_id", false),
	"error_code":                metadata.NullableStringField("ErrorCode", "error_code"),
	"error_reference":           metadata.NullableStringField("ErrorReference", "error_reference"),
	"expected_version":          metadata.BigIntField("ExpectedVersion", "expected_version", false),
	"failed_at":                 metadata.NullableTimeField("FailedAt", "failed_at"),
	"idempotency_key":           metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"next_retry_at":             metadata.NullableTimeField("NextRetryAt", "next_retry_at"),
	"operation_type":            metadata.StringField("OperationType", "operation_type", ""),
	"partition_cursor":          metadata.NullableStringField("PartitionCursor", "partition_cursor"),
	"previous_manifest_id":      metadata.UUIDField("PreviousManifestID", "previous_manifest_id", true),
	"requested_at":              metadata.TimeField("RequestedAt", "requested_at"),
	"retry_of_operation_id":     metadata.UUIDField("RetryOfOperationID", "retry_of_operation_id", true),
	"row_version":               metadata.BigIntField("RowVersion", "row_version", false),
	"started_at":                metadata.NullableTimeField("StartedAt", "started_at"),
	"status":                    metadata.EnumField("Status", "status", []string{"requested", "running", "succeeded", "failed", "cancelled"}),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
