package processingjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "processing_jobs"

var ResourceDefinition = metadata.BaseResource("ProcessingJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"version_id":    metadata.UUIDField("VersionID", "version_id", true),
	"blob_id":       metadata.UUIDField("BlobID", "blob_id", true),
	"job_type":      metadata.StringField("JobType", "job_type", ""),
	"profile_ref":   metadata.NullableStringField("ProfileRef", "profile_ref"),
	"base_job_ref":  metadata.StringField("BaseJobRef", "base_job_ref", ""),
	"cursor_json":   metadata.JSONField("CursorJson", "cursor_json"),
	"attempt_count": metadata.IntField("AttemptCount", "attempt_count", "0"),
	"max_attempts":  metadata.IntField("MaxAttempts", "max_attempts", ""),
	"failure_code":  metadata.NullableStringField("FailureCode", "failure_code"),
	"completed_at":  metadata.NullableTimeField("CompletedAt", "completed_at"),
	"status":        metadata.StringField("Status", "status", ""),
	"row_version":   metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
})
