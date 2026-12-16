package exportjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "export_jobs"

var ResourceDefinition = metadata.BaseResource("ExportJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"job_key":          metadata.StringField("JobKey", "job_key", ""),
	"selection_digest": metadata.StringField("SelectionDigest", "selection_digest", ""),
	"base_job_ref":     metadata.StringField("BaseJobRef", "base_job_ref", ""),
	"cursor_json":      metadata.JSONField("CursorJson", "cursor_json"),
	"exported_count":   metadata.BigIntField("ExportedCount", "exported_count", false),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
	"failure_code":     metadata.NullableStringField("FailureCode", "failure_code"),
	"status":           metadata.StringField("Status", "status", ""),
	"row_version":      metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
})
